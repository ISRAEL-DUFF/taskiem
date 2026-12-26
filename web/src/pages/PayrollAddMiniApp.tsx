// The Add someone form as a Telegram Mini App ("add musa to payroll" on
// Telegram; docs/spec/chat-pay-people.md, "As built: adding someone from
// the chat"). No web sign-in: Telegram's signed data for the account that
// opened it is the authority, checked by the server on every call, for
// the person that account is linked to. The account number is typed here
// and goes to Payrolla once; Taskiem's bot says in the chat who was added.

import { useEffect, useMemo, useState } from "react";
import { useLocation, useParams } from "react-router-dom";
import { ApiError, OFFLINE } from "../api";
import { Skeleton } from "../ui";
import { AddSheet } from "./PayrollTeam";
import { telegramInitData } from "./Connect";
import type { AddCalls, PayrollBank, TeamStaff } from "../lib/payrollteam";

interface Opened {
  business: string;
  staff: TeamStaff | null;
  banks: PayrollBank[];
}

/** The Mini App's own calls: its routes, with Telegram's signed data. */
function miniAppCalls(tenant: string, initData: string, banks: PayrollBank[]): AddCalls {
  const call = async <T,>(method: string, path: string, body?: unknown): Promise<T> => {
    let res: Response;
    try {
      res = await fetch(`/v1/telegram/payroll/${encodeURIComponent(tenant)}${path}`, {
        method,
        headers: { "Content-Type": "application/json", "X-Taskiem-Request": "1", "X-Telegram-Init-Data": initData },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch {
      throw new ApiError(0, OFFLINE);
    }
    const text = await res.text();
    let data: Record<string, unknown>;
    try {
      data = text ? (JSON.parse(text) as Record<string, unknown>) : {};
    } catch {
      data = { error: text };
    }
    if (!res.ok) throw new ApiError(res.status, String(data.error ?? res.statusText), [], data);
    return data as T;
  };
  return {
    banks: () => Promise.resolve({ banks }),
    check: (body) => call("POST", "/name-check", body),
    add: (body) => call("POST", "/team", body),
  };
}

/** /tg/payroll-add/:tenant?add=<staff id|new>&name=<name>. */
export function PayrollAddMiniApp() {
  const { tenant = "" } = useParams();
  const loc = useLocation();
  const [initData] = useState(() => telegramInitData(window.location.hash));
  const q = new URLSearchParams(loc.search);
  const add = q.get("add") ?? "new";
  const name = q.get("name") ?? "";
  const [opened, setOpened] = useState<Opened>();
  const [gone, setGone] = useState("");
  const calls = useMemo(() => miniAppCalls(tenant, initData, opened?.banks ?? []), [tenant, initData, opened]);
  useEffect(() => {
    // The fragment holds the Mini App's data: kept in memory, dropped
    // from the address bar.
    if (window.location.hash) window.history.replaceState(null, "", loc.pathname + loc.search);
    fetch(`/v1/telegram/payroll/${encodeURIComponent(tenant)}/add?add=${encodeURIComponent(add)}`, {
      headers: { "X-Taskiem-Request": "1", "X-Telegram-Init-Data": initData },
    })
      .then(async (r) => {
        const d = (await r.json().catch(() => ({}))) as Opened & { error?: string };
        if (!r.ok) throw new Error(d.error || "This form can't open here.");
        setOpened(d);
      })
      .catch((e: Error) => setGone(e.message === "Failed to fetch" ? OFFLINE : e.message));
    // Once, as the page opens.
  }, []);
  if (gone)
    return (
      <div className="login card">
        <h1>This form can't open</h1>
        <p className="error" role="alert">
          {gone.charAt(0).toUpperCase() + gone.slice(1)}.
        </p>
      </div>
    );
  if (!opened) return <Skeleton rows={4} label="Opening the form…" />;
  return (
    <>
      <p className="hint" style={{ textAlign: "center" }}>
        {opened.business}
      </p>
      <AddSheet
        bare
        from={opened.staff ?? undefined}
        name={name}
        calls={calls}
        onClose={() => undefined}
        onAdded={() => undefined}
      />
    </>
  );
}
