# The review sites

The new website ([version 7](../experiment-3/README.md)) and the [help site](../help/README.md), on Vercel for reviewers, before either is public. They are apart from taskiem.ng, which stays as it is until the founder says to change it.

| Site | Address | Vercel project |
| --- | --- | --- |
| The new website | <https://taskiem-website-review.vercel.app> | `taskiem-website-review` |
| The help | <https://taskiem-help-review.vercel.app> | `taskiem-help-review` |

**Who can open them.** Only someone with the review code, in the link (`?key=…`) or typed on the page. The link puts a cookie on their device for sixty days and takes the code out of the address. Search engines are told to keep away. The founder has the code; it is never written in this repository, which is public. Each site has the same code.

**To change the code** (a link went too far), choose a long random one, put its SHA-256 in `middleware.js` (`printf %s "the-code" | sha256sum`) and push. Every old link and cookie stops working at once.

**To change a page,** edit the site's own sources and push to the branch named in `.github/workflows/review-sites.yml`. It builds both, publishes them, and checks that they do not open without the code.

```sh
(cd website/help/src && npm ci) && (cd website/experiment-3/v7/src && npm ci)
node website/review/build.mjs   # website/review/dist/website and /help
```

## Before they are public

- **The website:** Inventory, Your records, Your page and For fintechs are on the live site and have no page here yet. Terms and Privacy lead to the live site's.
- **The help:** it describes the app with the fixes on this branch, so it goes public with their release. `docs/help/public.json` names what is off for customers. `node website/help/src/build.mjs --public https://help.taskiem.ng` makes the public one, with its list of pages for search engines.
