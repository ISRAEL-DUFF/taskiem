// Moves the pretend story on:  node stage.mjs circle-2
import * as set from "./settings.mjs";
import { scenes } from "./story.mjs";

const scene = process.argv[2];
if (!scene || !Object.hasOwn(scenes, scene)) {
  console.log(`Say which: ${Object.keys(scenes).join(", ")}`);
  process.exit(1);
}
const r = await fetch(new URL("/stage", process.env.STAGE_ADDRESS || set.address), { method: "POST", headers: { Authorization: `Bearer ${process.env.STAGE_KEY}` }, body: scene });
console.log((await r.text()).trim());
process.exitCode = r.ok ? 0 : 1;
