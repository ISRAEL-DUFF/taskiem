# The help site's sample

The look approved for the help site on 28 December 2026: the app's own screens on 3D phones, with the taps played, and no drawings. One guide is written, "Take an order". It is a sample to build from, not the live help site. The pages themselves are written by the method in [docs/help](../../docs/help/README.md).

- `index.html`, `stage.js` and the pictures are the built page. Serve the folder with any web server.
- `src/page.html`, `src/stage.js` and `src/guides.json` are the sources: `cd website/help-sample/src && npm install && node build.mjs`.
- `src/capture/` is how the pictures were taken: Flutter tests that draw the app's own widgets with example data, run in a throwaway copy of `mobile/`, and a script that adds the phone's status bar. They are kept for reference and are not run by the app's own tests.

The new website ([version 7](../experiment-3/v7)) uses the same look.
