// Cuts a film's footage into the frames its scenes show (video/README.md):
// each shot in films/<film>/shots.json, from films/<film>/footage/<shot>.mp4
// to out/<film>/live/<shot>-<size>/0000.jpg….
//
//   node video/motion/footage.mjs juggle [--size 16x9|9x16|1x1] [--shots a,b]
//
// A shot: "from" and "dur" in seconds; "rate" under 1 slows it, the frames
// between drawn by motion; "9x16" and "1x1" say where the middle of the crop
// is across the picture (0 to 1), or [[second, where], …] to follow someone.
// "only" cuts it in one size, for every format.

import { readFile, mkdir, rm } from "node:fs/promises";
import { spawn } from "node:child_process";
import { cpus } from "node:os";
import path from "node:path";
import { film } from "../film.mjs";

const [name, ...args] = process.argv.slice(2);
const flag = (k) => (args.includes(`--${k}`) ? args[args.indexOf(`--${k}`) + 1] : undefined);
const f = await film(name);
const fps = f.config.fps ?? 30;
const shots = JSON.parse(await readFile(path.join(f.dir, "shots.json"), "utf8"));
const sizes = { "16x9": [1920, 1080], "9x16": [1080, 1920], "1x1": [1080, 1080] };
const picked = flag("shots")?.split(",");

// Where the crop looks over time: from point to point, easing in and out.
function along(points) {
  if (typeof points === "number") return String(points);
  let e = String(points.at(-1)[1]);
  for (let i = points.length - 2; i >= 0; i--) {
    const [t0, a] = points[i];
    const [t1, b] = points[i + 1];
    const u = `((t-${t0})/${t1 - t0})`;
    e = `if(lt(t,${t1}),${a}+${(b - a).toFixed(4)}*(3*pow(${u},2)-2*pow(${u},3)),${e})`;
  }
  return points[0][0] > 0 ? `if(lt(t,${points[0][0]}),${points[0][1]},${e})` : e;
}

async function cut(shot, size) {
  const s = shots[shot];
  const [w, h] = sizes[size];
  const dir = path.join(f.out, "live", `${shot}-${size}`);
  await rm(dir, { recursive: true, force: true });
  await mkdir(dir, { recursive: true });
  const rate = s.rate ?? 1;
  const n = Math.ceil(s.dur * fps);
  const vf = [
    `setpts=(PTS-STARTPTS)/${rate}`,
    // The last frame is held a moment, so the frames between reach the end.
    rate === 1 ? null : `tpad=stop_mode=clone:stop_duration=0.5,minterpolate=fps=${fps}:mi_mode=mci:mc_mode=aobmc:me_mode=bidir:vsbmc=1:scd=none`,
    size === "16x9" ? null : `crop=w=trunc(ih*${w}/${h}/2)*2:h=ih:x='max(0,min(iw-ow,iw*(${along(s[size])})-ow/2))':y=0`,
    `scale=${w}:${h}:flags=lanczos`,
    "unsharp=5:5:0.5:5:5:0",
  ].filter(Boolean);
  await new Promise((ok, fail) => {
    const p = spawn("ffmpeg", ["-loglevel", "error", "-y", "-ss", String(s.from), "-i", path.join(f.dir, "footage", `${shot}.mp4`), "-vf", vf.join(","), "-frames:v", String(n), "-r", String(fps), "-start_number", "0", "-q:v", "2", path.join(dir, "%04d.jpg")], { stdio: ["ignore", "ignore", "inherit"] });
    p.on("close", (c) => (c === 0 ? ok() : fail(new Error(`${shot} ${size}: ffmpeg exit ${c}`))));
  });
}

const queue = Object.keys(shots)
  .filter((s) => !picked || picked.includes(s))
  .flatMap((s) => (shots[s].only ? [shots[s].only] : flag("size") ? [flag("size")] : Object.keys(sizes)).map((z) => [s, z]));
const total = queue.length;
await Promise.all(Array.from({ length: Math.min(4, cpus().length) }, async () => {
  for (let j = queue.shift(); j; j = queue.shift()) await cut(...j);
}));
console.log(`${total} cuts in ${path.join(f.out, "live")}`);
