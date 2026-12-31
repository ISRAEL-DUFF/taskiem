import { describe, expect, it } from "vitest";
import type { AuthField, ConnectorInfo } from "../api";
import { alreadyConnected, canCheck, completeLabel, connectorOf, eventsInWords, fieldsToComplete, keyFields, keyProblem, linkResult, modesOf, needsConnection, pollNote, saysOptional, signsInOnly, splitFields, unchecked, withMoneyLogWebhooks } from "./connections";
import { connectionLabel, connectorID, pickable } from "../forms/ConnectionPicker";
import { sheetIdOf } from "../forms/SheetChooser";

const xenibase: ConnectorInfo = {
  ref: "xenibase@1",
  id: "xenibase",
  version: "1.1.0",
  name: "Xenibase",
  auth: {
    type: "api_key",
    fields: [
      { key: "token", label: "Token", secret: true },
      { key: "project_id", label: "Project" },
      { key: "org_id", label: "Organisation", required: false },
      { key: "base_url", label: "Server", required: false },
      { key: "secret_key", label: "Secret key", secret: true, required: false },
      { key: "api_url", label: "Data API URL", required: false },
    ],
    oauth2: { authorize_url: "${server}/oauth/authorize", token_url: "${server}/api/v1/oauth/token", scopes: ["read", "write"], pkce: true, fields_from_token: { token: "access_token", org_id: "org_id", project_id: "project_ids[0]", base_url: "${server}" } },
  },
  oauth_linkable: true,
  actions: {},
  triggers: [],
};
const plain: ConnectorInfo = { ...xenibase, ref: "paystack@1", id: "paystack", name: "Paystack", auth: { type: "api_key", fields: [{ key: "secret_key", label: "Secret key", secret: true }] }, oauth_linkable: undefined };

describe("linkResult", () => {
  it("reads the new connection's id", () => {
    expect(linkResult("?linked=abc")).toEqual({ linked: "abc" });
  });
  it("reads what went wrong, decoded", () => {
    expect(linkResult("?error=You+did+not+approve+the+connection+in+Xenibase")).toEqual({ error: "You did not approve the connection in Xenibase" });
  });
  it("is empty otherwise", () => {
    expect(linkResult("")).toEqual({});
    expect(linkResult("?environment=prod")).toEqual({});
  });
});

describe("fieldsToComplete", () => {
  it("lists the optional fields the token does not fill", () => {
    expect(fieldsToComplete(xenibase)?.map((f) => f.key)).toEqual(["secret_key", "api_url"]);
  });
  it("asks for the webhook secret a service gives only after it has the address", () => {
    const pos: ConnectorInfo = {
      ...plain,
      id: "moniepoint_pos",
      auth: {
        type: "api_key",
        fields: [
          { key: "client_id", label: "API client ID" },
          { key: "webhook_secret", label: "Webhook secret", secret: true, required: false },
          { key: "environment", label: "Environment", required: false },
        ],
      },
    };
    expect(fieldsToComplete(pos)?.map((f) => f.key)).toEqual(["webhook_secret"]);
    expect(completeLabel(pos)).toBe("Set webhook secret");
    expect(completeLabel(xenibase)).toBe("Add fields");
  });
  it("is empty for a connector that wants nothing more, or none", () => {
    expect(fieldsToComplete(plain)).toEqual([]);
    expect(fieldsToComplete(undefined)).toEqual([]);
  });
});

describe("changing a saved connection", () => {
  const wa: ConnectorInfo = {
    ...plain,
    id: "whatsapp",
    auth: { type: "api_key", fields: [{ key: "access_token", label: "Token", secret: true }, { key: "app_secret", label: "App secret", secret: true, required: false }, { key: "made", label: "Made", secret: true, required: false, generate: "webhook_token" }], test: { action: "me" } },
  };
  it("offers every field a person pastes, the optional ones too, never one Taskiem makes", () => {
    expect(keyFields(wa).map((f) => f.key)).toEqual(["access_token", "app_secret"]);
  });
  it("says checked only where Taskiem can ask", () => {
    expect(canCheck(wa)).toBe(true);
    expect(unchecked(wa, "api_key")).toBe(false);
    expect(unchecked(plain, "api_key")).toBe(true);
    expect(unchecked(plain, "oauth2")).toBe(false);
    expect(unchecked({ ...plain, auth: { type: "none", fields: null } }, "none")).toBe(false);
  });
  it("finds the ones already there, in the same environment", () => {
    const conns = [
      { connector: "paystack", environment: "prod", status: "active", name: "main" },
      { connector: "paystack", environment: "dev", status: "active", name: "main" },
      { connector: "paystack", environment: "prod", status: "expired", name: "old" },
      { connector: "paystack", environment: "prod", status: "active", name: "taskiem", platform: "taskiem" },
    ];
    expect(alreadyConnected(conns, "paystack", "prod").map((c) => c.name)).toEqual(["main"]);
  });
});

describe("connectorOf", () => {
  it("finds a connector by the id a connection names", () => {
    expect(connectorOf([plain, xenibase], "xenibase")?.name).toBe("Xenibase");
    expect(connectorOf([plain], "xenibase")).toBeUndefined();
    expect(connectorOf(undefined, "xenibase")).toBeUndefined();
  });
});

const secretKey: AuthField = {
  key: "secret_key",
  label: "Secret key",
  secret: true,
  prefixes: [
    { prefix: "sk_live_", mode: "live", label: "Live (real money)" },
    { prefix: "sk_test_", mode: "test", label: "Test (practice)" },
  ],
  refuse: [{ prefix: "pk_", message: "That is your public key." }],
};

describe("guided keys", () => {
  it("says what is wrong with a pasted key, as the server does", () => {
    expect(keyProblem(secretKey, "pk_live_1", "live")).toBe("That is your public key.");
    expect(keyProblem(secretKey, "sk_test_1", "live")).toBe("that is a test (practice) secret key, but you chose live (real money); copy the live (real money) secret key instead");
    expect(keyProblem(secretKey, "hello", "test")).toBe("that does not look like your secret key: it starts with sk_test_");
    expect(keyProblem(secretKey, "sk_live_1", "live")).toBe("");
    expect(keyProblem(secretKey, "", "live")).toBe("");
    expect(keyProblem({ key: "k", label: "API key" }, "anything")).toBe("");
  });
  it("offers live and test as choices, and keeps optional fields aside", () => {
    const c = { auth: { type: "api_key", fields: [secretKey, { key: "hash", label: "Hash", required: false }] } } as unknown as ConnectorInfo;
    expect(modesOf(c)).toEqual([
      { mode: "live", label: "Live (real money)", available: true },
      { mode: "test", label: "Test (practice)", available: true },
    ]);
    expect(splitFields(c).main.map((f) => f.key)).toEqual(["secret_key"]);
    expect(splitFields(c).more.map((f) => f.key)).toEqual(["hash"]);
  });
  it("never asks for a token Taskiem makes itself", () => {
    const prembly = {
      auth: {
        type: "api_key",
        fields: [
          { key: "api_key", label: "Secret key", secret: true },
          { key: "callback_token", label: "Webhook token", secret: true, required: false, generate: "webhook_token" },
        ],
      },
    } as unknown as ConnectorInfo;
    expect(splitFields(prembly).main.map((f) => f.key)).toEqual(["api_key"]);
    expect(splitFields(prembly).more).toEqual([]);
    // Remita's keys, a server's password: shown, and not said to be optional.
    const remita: ConnectorInfo = { ...plain, id: "remita", auth: { type: "api_key", fields: [{ key: "secret_key", label: "Secret", secret: true, required: false }, { key: "merchant_id", label: "Merchant", required: false }, { key: "environment", label: "Environment", required: false }] } };
    expect(splitFields(remita).main.map((f) => f.key)).toEqual(["secret_key", "merchant_id"]);
    expect(splitFields(remita).more.map((f) => f.key)).toEqual(["environment"]);
    expect(saysOptional(remita, remita.auth.fields?.[0] as AuthField)).toBe(false);
    expect(signsInOnly(remita)).toBe(false);
    expect(signsInOnly({ ...plain, auth: { type: "oauth2", fields: [] } })).toBe(true);
  });

  it("offers host modes, the ones without an address here as not set up", () => {
    const iswallet: ConnectorInfo = {
      ...xenibase,
      ref: "iswallet@1",
      id: "iswallet",
      name: "iswallet",
      auth: {
        type: "api_key",
        fields: [{ key: "api_key", label: "API key", secret: true }],
        modes: [
          { mode: "live", label: "Live (real money)" },
          { mode: "test", label: "Test (practice)", base_url: "https://synledger.name.ng/iwallet" },
        ],
      },
    };
    expect(modesOf(iswallet)).toEqual([
      { mode: "live", label: "Live (real money)", available: false },
      { mode: "test", label: "Test (practice)", available: true },
    ]);
  });
});

describe("connection pickers", () => {
  it("offers the service's connections once each, prod's first", () => {
    const list = [
      { connector: "paystack", name: "main", environment: "dev", status: "active", mode: "test" },
      { connector: "paystack", name: "main", environment: "prod", status: "expired", mode: "live" },
      { connector: "termii", name: "main", environment: "prod", status: "active" },
    ];
    expect(pickable(list, "paystack@1")).toEqual([{ name: "main", status: "expired", mode: "live" }]);
    expect(connectorID("paystack@1")).toBe("paystack");
    expect(connectionLabel({ name: "main", status: "active", mode: "test" })).toBe("main (test key: no real money)");
    expect(connectionLabel({ name: "main", status: "expired" })).toBe("main (expired)");
  });
  it("finds a spreadsheet's id in its link", () => {
    expect(sheetIdOf("https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789/edit#gid=0")).toBe("1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789");
    expect(sheetIdOf("1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789")).toBe("1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789");
    expect(sheetIdOf("my sales sheet")).toBe("");
  });
  it("needs no connection for a connector without auth", () => {
    expect(needsConnection(xenibase)).toBe(true);
    expect(needsConnection({ ...xenibase, auth: { type: "none", fields: null } })).toBe(false);
    expect(needsConnection({ ...xenibase, auth: { type: "", fields: null } })).toBe(false);
  });
});

describe("generateRsaKeyPair", () => {
  it("makes a private key to keep and a public key to give the provider, as PEM blocks", async () => {
    const { generateRsaKeyPair } = await import("./connections");
    const pair = await generateRsaKeyPair();
    expect(pair.privatePem.startsWith("-----BEGIN PRIVATE KEY-----\n")).toBe(true);
    expect(pair.privatePem.trimEnd().endsWith("-----END PRIVATE KEY-----")).toBe(true);
    expect(pair.publicPem.startsWith("-----BEGIN PUBLIC KEY-----\n")).toBe(true);
    expect(pair.publicPem.trimEnd().endsWith("-----END PUBLIC KEY-----")).toBe(true);
    // Base64 lines of at most 64 characters, and the public key is short.
    const lines = pair.publicPem.trim().split("\n").slice(1, -1);
    expect(lines.every((l) => l.length <= 64 && /^[A-Za-z0-9+/=]+$/.test(l))).toBe(true);
    expect(lines.length).toBeGreaterThan(2);
  });
});

describe("money log webhooks", () => {
  const hook = { trigger: "charge_event", title: "Payments you receive", url: "https://h.test/hooks/t/connectors/paystack@1/charge_event?connection=main&env=prod", events: ["payment.received"], verification: "", where: "" };
  it("names the events in words", () => {
    expect(eventsInWords(["payment.received", "payment.returned"])).toBe("payments received and payments returned");
    expect(eventsInWords(["payout.failed", "payout.reversed", "payout.settled"])).toBe("transfers that failed, transfers reversed and transfers that went through");
    expect(eventsInWords(["pos.sale"])).toBe("POS sales");
    expect(eventsInWords(["something.new"])).toBe("something.new");
  });
  it("says when Taskiem also polls", () => {
    expect(pollNote(undefined)).toBe("");
    expect(pollNote(5)).toContain("every 5 minutes, so this is optional");
    expect(pollNote(1)).toContain("every minute");
  });
  it("shows only prod connections that have addresses", () => {
    const conns = [
      { id: "a", environment: "prod", money_log_webhooks: [hook] },
      { id: "b", environment: "dev", money_log_webhooks: [hook] },
      { id: "c", environment: "prod", money_log_webhooks: [] },
      { id: "d", environment: "prod" },
    ];
    expect(withMoneyLogWebhooks(conns).map((c) => c.id)).toEqual(["a"]);
  });
});
