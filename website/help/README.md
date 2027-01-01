# The help site

The help manual ([docs/help](../../docs/help/README.md)) as pages to read, in the look approved on 28 December 2026 ([the sample](../help-sample/README.md)): the app's own screens on phones, in dark pine, lime and white.

```bash
cd website/help/src && npm install && node build.mjs
```

It writes `dist/` (not committed): a home page, one page for each guide in `docs/help`, and a search of every guide, task, setting, fix and question. Serve the folder with any web server. The words are never edited here: change the guide and build again.

- `src/pictures.json` names each guide's picture, then the ones its phone turns to as a task is opened (`"part of the task's heading": "picture"`).
- `p/` holds the pictures: the app's own screens with example data, taken by the app's tests. To take one, copy `mobile/` to a scratch folder, put `website/help-sample/src/capture/looks.dart` over its `test/looks.dart`, and run the tests that call `looks(t, '<name>')` with `SITE_DIR` set to an empty folder. Then `python3 pictures.py <that folder> <folder of status bars>`; `website/help-sample/src/capture/sb7.cjs` draws the status bars.
- The private site holds at most 512 files. `node build.mjs --packed` also writes `dist-packed/`, where each guide carries its own pictures in its page: put that one up there. `dist/` keeps the pictures as files of their own, for the public site.
- `AREAS` in `src/build.mjs` lists the areas whose pages are all written. Add an area there when its pages are.

It is a private draft. It goes public when the founder says so, with only the guides whose features are on for customers.

Reviewers read it on a private address: [website/review](../review/README.md). The public one is built with `node build.mjs --public https://help.taskiem.ng`, which leaves out what `docs/help/public.json` says is off and adds the list of pages for search engines and the picture shown when a link is shared (`share.png`).
