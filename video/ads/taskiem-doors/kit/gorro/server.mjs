// A pretend savings company with a system of its own, as in the film "Two
// Doors". Every figure is made up. GUIDE.md says how to run it.
import crypto from "node:crypto";
import fs from "node:fs";
import http from "node:http";
import { app } from "./taskiem.mjs";
import * as set from "./settings.mjs";
import { names, scenes, start, story } from "./story.mjs";

const WEEK = 7 * 24 * 3600 * 1000;

/** What must outlive a restart: the story, and the answer each request got. */
export function keep(file) {
  let now = { story: start(), answers: {} };
  if (file && fs.existsSync(file)) now = JSON.parse(fs.readFileSync(file, "utf8"));
  const write = () => {
    now.answers = Object.fromEntries(Object.entries(now.answers).filter(([, a]) => Date.now() - a.at <= WEEK));
    if (!file) return;
    fs.writeFileSync(`${file}.new`, JSON.stringify(now), { mode: 0o600 });
    fs.renameSync(`${file}.new`, file);
  };
  return {
    get story() {
      return now.story;
    },
    set story(s) {
      now.story = s;
    },
    write,
    answers: {
      get: async (id) => now.answers[id]?.answer,
      set: async (id, answer) => {
        now.answers[id] = { at: Date.now(), answer };
        write();
      },
    },
  };
}

const same = (a, b) => {
  const h = (x) => crypto.createHash("sha256").update(x).digest();
  return crypto.timingSafeEqual(h(a), h(b));
};

/** The whole server: what Taskiem asks at /taskiem, and the director's /stage. */
export function serve({ keys, pinKey, stageKey, file, log = () => {}, ...who }) {
  const kept = keep(file);
  const answer = story(who);
  const one = (q) => {
    const { out, after } = answer(q, kept.story);
    kept.story = after;
    log(`${q.kind} ${q.command ?? ""}${q.preview ? " (preview)" : ""}${q.mode === "test" ? " (test)" : ""}: ${out ? Object.keys(out)[0] : "nothing to say"}`);
    return out;
  };
  const all = (list) => Object.fromEntries(list.map((n) => [n, one]));
  const { listener } = app({ keys, pinKey, store: kept.answers, commands: all(names.commands), on: all(names.on) });

  async function stage(req, res) {
    if (!stageKey || !same(req.headers.authorization ?? "", `Bearer ${stageKey}`)) return void res.writeHead(401).end("The stage key is wrong, or the server has none.\n");
    let scene = "";
    for await (const c of req) if ((scene += c).length > 100) break;
    if (!Object.hasOwn(scenes, scene)) return void res.writeHead(404).end(`There is no such scene. These are: ${Object.keys(scenes).join(", ")}\n`);
    kept.story = { ...scenes[scene](kept.story), people: kept.story.people, asked: kept.story.asked, counted: kept.story.counted };
    kept.write();
    log(`stage: ${scene}`);
    res.writeHead(200).end(`The story is at "${scene}".\n`);
  }

  return http.createServer((req, res) => {
    const path = (req.url ?? "").split("?")[0];
    if (req.method === "POST" && path === "/taskiem") return void listener(req, res);
    if (req.method === "POST" && path === "/stage") return void stage(req, res).catch(() => res.destroy());
    if (req.method === "GET" && path === "/") return void res.writeHead(200, { "Content-Type": "text/plain" }).end("The demo is running.\n");
    res.writeHead(404).end();
  });
}

if (process.argv[1] && import.meta.url === new URL(`file://${fs.realpathSync(process.argv[1])}`).href) {
  const keys = [process.env.TASKIEM_APP_KEY, process.env.TASKIEM_APP_NEXT_KEY].filter(Boolean);
  if (!keys.length) console.warn("TASKIEM_APP_KEY is empty: every request is refused until you fill it in (GUIDE.md, step 4).");
  fs.mkdirSync(set.here("data/"), { recursive: true });
  const cast = set.castFile();
  const server = serve({
    keys,
    pinKey: set.pinKey(),
    stageKey: process.env.STAGE_KEY,
    file: set.here("data/state.json").pathname,
    name: set.name,
    word: set.word,
    cast,
    real: set.realPayments,
    most: set.mostNaira,
    log: (line) => console.log(new Date().toISOString().slice(11, 19), line),
  }).listen(Number(process.env.PORT ?? 8080), () => {
    console.log(`/${set.word} listens on port ${server.address().port}. ${cast.size} of 18 parts are given to a phone number.`);
    console.log(set.realPayments ? `REAL PAYMENTS ARE ON: saving takes real money, ₦${set.mostNaira.toLocaleString("en-NG")} at most at a time.` : "Real payments are off: saving changes pretend figures only.");
  });
}
