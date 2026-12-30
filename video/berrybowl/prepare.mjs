// Off camera, after world-full.sh: riders Ibrahim and Kunle have tapped in (so
// Taskiem reaches them on WhatsApp), and the owner has asked riders for a photo
// at the door (Deliveries > How orders are offered).
import { session, tapIn, RIDERS, BASE } from "./riders-bb.mjs";
const s = await session("berry");
const H = { "X-Taskiem-Request": "1" };
await tapIn(s.rq, RIDERS.Ibrahim);
await tapIn(s.rq, RIDERS.Kunle);
const cur = await (await s.rq.get(BASE + "/v1/dispatch/settings", { headers: H })).json();
const put = await s.rq.put(BASE + "/v1/dispatch/settings", { headers: H, data: { ...cur, proof: true } });
if (!put.ok()) throw new Error("dispatch settings: " + put.status());
console.log("riders tapped in; photo at the door on");
await s.close();
