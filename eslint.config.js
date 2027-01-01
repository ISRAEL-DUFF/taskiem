import js from "@eslint/js";
import tseslint from "typescript-eslint";

export default tseslint.config(
  // .claude/ holds agent worktrees (other checkouts of this repository);
  // site/ is the built docs site (make docs); web/public/ocr/ is Tesseract.js,
  // copied from node_modules before dev and build (web/scripts/ocr-assets.mjs).
  { ignores: ["**/dist/**", "**/node_modules/**", "web/test-results/**", "web/playwright-report/**", ".claude/**", "site/**", "web/e2e/demo/**", "web/public/ocr/**"] },
  js.configs.recommended,
  ...tseslint.configs.strict,
  // Plain scripts the public host serves to browsers (docs/public-host.md).
  {
    files: ["engine/**/*.js"],
    languageOptions: {
      sourceType: "script",
      // navigator to Blob: the family page's Ask by voice (family-ask.js, docs/spec/voice.md §36).
      globals: { window: "readonly", document: "readonly", crypto: "readonly", TextEncoder: "readonly", setTimeout: "readonly", URLSearchParams: "readonly", navigator: "readonly", fetch: "readonly", clearTimeout: "readonly", MediaRecorder: "readonly", Blob: "readonly" },
    },
  },
  // The spec's drawing scripts (docs/spec/voice/shot.cjs) run on Node with Playwright.
  {
    files: ["docs/spec/**/*.cjs"],
    languageOptions: { sourceType: "commonjs", globals: { require: "readonly", process: "readonly", console: "readonly" } },
    rules: { "@typescript-eslint/no-require-imports": "off" },
  },
  // The phone app's fixture recorder (mobile/tool/capture.mjs) runs on Node.
  {
    files: ["mobile/tool/*.mjs", "docs/store/*/*.mjs", "web/scripts/ocr-assets.mjs"],
    languageOptions: { globals: { process: "readonly", console: "readonly", URL: "readonly" } },
  },
  // The sample company service for business apps (examples/company-app) runs on Node.
  {
    files: ["examples/company-app/*.mjs"],
    languageOptions: { globals: { process: "readonly", console: "readonly", Buffer: "readonly", fetch: "readonly" } },
  },
  // The explainer's renderer, the recordings and the how-to videos
  // (video/README.md) run on Node; the scenes'
  // timeline runs in Chromium.
  {
    files: ["video/*.mjs", "video/recording/*.mjs", "video/howto/*.mjs"],
    languageOptions: { globals: { process: "readonly", console: "readonly", window: "readonly", document: "readonly" } },
  },
  // The Berrybowl film, the ad's renderer and the characters' assembler: as above, with a server of
  // its own standing in for others (video/berrybowl/fakes-bb.mjs).
  {
    files: ["video/berrybowl/*.mjs", "video/ads/*/*.mjs", "video/ads/*/kit/*/*.mjs", "video/characters/*.mjs"],
    languageOptions: {
      globals: { process: "readonly", console: "readonly", window: "readonly", document: "readonly", fetch: "readonly", URL: "readonly", Buffer: "readonly", setTimeout: "readonly", structuredClone: "readonly" },
    },
  },
  // The 3D films (video/ads/taskiem-story/README.md): each film's scenes and
  // their shared parts are modules bundled for Chromium; the scripts that take
  // pictures of the real web pages run on Node, their callbacks in Chromium.
  // Their timelines read as conditions on a moment: t > 3 && show(x).
  {
    files: ["video/ads/*/film.js", "video/ads/*/kit.js"],
    languageOptions: { globals: { window: "readonly", document: "readonly", Image: "readonly", Path2D: "readonly", setTimeout: "readonly", console: "readonly" } },
    rules: { "@typescript-eslint/no-unused-expressions": ["error", { allowShortCircuit: true, allowTernary: true }] },
  },
  {
    files: ["video/ads/*/*/*.cjs"],
    languageOptions: {
      sourceType: "commonjs",
      globals: { require: "readonly", __dirname: "readonly", process: "readonly", console: "readonly", setTimeout: "readonly", document: "readonly", getComputedStyle: "readonly", DOMMatrix: "readonly" },
    },
    rules: { "@typescript-eslint/no-require-imports": "off" },
  },
  {
    files: ["video/kit/kit.js"],
    languageOptions: {
      sourceType: "script",
      globals: { window: "readonly", document: "readonly", location: "readonly", addEventListener: "readonly", performance: "readonly", requestAnimationFrame: "readonly", URLSearchParams: "readonly" },
    },
  },
  // The service worker of chat push (docs/spec/chat-push.md): a plain script a
  // browser runs apart from the page; its functions are also run by a test.
  {
    files: ["web/public/sw.js"],
    languageOptions: {
      sourceType: "script",
      globals: {
        self: "readonly", module: "writable", fetch: "readonly", URL: "readonly", JSON: "readonly", ServiceWorkerGlobalScope: "readonly",
        btoa: "readonly", AbortController: "readonly", setTimeout: "readonly", clearTimeout: "readonly", Response: "readonly",
      },
    },
  },
  // The card maker's Node script, whose callbacks also run in the browser (docs/strategy/marketing/cards).
  {
    files: ["docs/strategy/marketing/cards/*.mjs", "docs/strategy/marketing/social/images/*.mjs", "docs/strategy/marketing/social/intro/*.mjs", "docs/strategy/marketing/guides/*.mjs"],
    languageOptions: {
      globals: { process: "readonly", console: "readonly", window: "readonly", document: "readonly" },
    },
  },
  // Website experiment 2 (website/experiment-2/README.md): its build runs on
  // Node and in Chromium, its page script in browsers.
  {
    files: ["website/experiment-2/*.mjs"],
    languageOptions: {
      globals: { process: "readonly", console: "readonly", window: "readonly", document: "readonly", DOMParser: "readonly", Node: "readonly" },
    },
  },
  {
    files: ["website/experiment-2/site.js"],
    languageOptions: {
      sourceType: "script",
      globals: { window: "readonly", document: "readonly", setTimeout: "readonly", performance: "readonly", requestAnimationFrame: "readonly", IntersectionObserver: "readonly", ResizeObserver: "readonly" },
    },
  },
  // The website (website/site/README.md) and experiment 3's preview: the builds run on Node, the scripts in browsers.
  {
    files: ["website/site/*.mjs", "website/experiment-3/*.mjs"],
    languageOptions: { globals: { process: "readonly", console: "readonly" } },
  },
  {
    files: ["website/site/assets/*.js"],
    languageOptions: {
      sourceType: "script",
      globals: { window: "readonly", document: "readonly", localStorage: "readonly", addEventListener: "readonly", matchMedia: "readonly", IntersectionObserver: "readonly", CustomEvent: "readonly", innerHeight: "readonly" },
    },
  },
  // The engineering atlas (docs/atlas/README.md): its build runs on Node,
  // its page script in browsers.
  {
    files: ["docs/atlas/*.mjs"],
    languageOptions: { globals: { process: "readonly", console: "readonly", Buffer: "readonly" } },
  },
  {
    files: ["docs/atlas/src/*.js"],
    languageOptions: {
      sourceType: "script",
      globals: {
        window: "readonly", document: "readonly", location: "readonly", localStorage: "readonly", navigator: "readonly",
        setTimeout: "readonly", IntersectionObserver: "readonly", HTMLElement: "readonly", Element: "readonly", Node: "readonly",
      },
    },
  },
  {
    files: ["**/*.ts", "**/*.tsx"],
    languageOptions: { parserOptions: { tsconfigRootDir: import.meta.dirname } },
    rules: {
      "@typescript-eslint/consistent-type-imports": "error",
    },
  },
);
