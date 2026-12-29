# Runbook: release the phone app to Google Play

From a merge on main to a new version on people's phones. The **server goes first**: an app built from main may use what production's server does not have yet.

Each step ends with a **check**. Stop at the first check that fails and see [When something fails](#when-something-fails).

| | Where |
| --- | --- |
| Production server | `https://app.taskiem.ng`, one VM with the [VM kit](../vm.md) |
| Staging server, where test builds connect | `https://staging.ispend.name.ng` |
| The app in Play | `app.taskiem.chat`, a company account |
| Making the upload key, and building on your own computer | [mobile/README.md](../../mobile/README.md), "Releasing to Google Play" |
| The listing: words, pictures, Play's questions, releases so far | [listing.md](../store/google-play/listing.md) |

**Never paste the upload key, its passwords or the whole `taskiem.env` in a chat, an issue or a commit.** The key's name, its SHA-256 fingerprints and the `TASKIEM_ANDROID_APP` line are safe to share.

## 1. Once: give GitHub the upload key

1. **Check the key's name.** The build expects `upload`:

   ```sh
   keytool -list -keystore taskiem-upload.jks
   ```

   It prints a line starting with the name. If it is not `upload`, change `TASKIEM_UPLOAD_KEY_ALIAS` in `.github/workflows/mobile-release.yml`.
2. **Turn the key file into text**, which is copied, ready to paste:

   | On | Run, in the key file's folder |
   | --- | --- |
   | Mac | `base64 -i taskiem-upload.jks \| pbcopy` |
   | Windows (PowerShell) | `[Convert]::ToBase64String([IO.File]::ReadAllBytes("$PWD\taskiem-upload.jks")) \| Set-Clipboard` |
   | Linux | `base64 -w0 taskiem-upload.jks` (prints it: copy it all) |
3. **Add three secrets** in GitHub: Settings › Environments › **production** › Environment secrets:

   | Name | Value |
   | --- | --- |
   | `TASKIEM_UPLOAD_KEYSTORE` | The text from step 2 |
   | `TASKIEM_UPLOAD_STORE_PASSWORD` | The key file's password |
   | `TASKIEM_UPLOAD_KEY_PASSWORD` | The key's own password (the same, unless it was given another) |

**Check:** all three names are listed under the production environment, not under the repository's own secrets.

## 2. Once: tell the server about the app

This lets Taskiem's links open the app, and passkeys made in the app sign in. The value holds **two** fingerprints (SHA-256), both in Play Console › Test and release › App integrity: the **app signing key's** and the **upload key's**.

On the production server:

1. Keep a copy, then open the settings:

   ```sh
   sudo cp -p /opt/taskiem/taskiem.env /opt/taskiem/taskiem.env.before
   sudo nano /opt/taskiem/taskiem.env
   ```
2. Add one line, with nothing before or after it. Each fingerprint has its own quotes, with a comma **between** them:

   ```text
   TASKIEM_ANDROID_APP={"package":"app.taskiem.chat","sha256":["AA:BB:…","CC:DD:…"]}
   ```
3. **Test the line before restarting.** The server does not start with a bad one:

   ```sh
   sudo grep '^TASKIEM_ANDROID_APP=' /opt/taskiem/taskiem.env | cut -d= -f2- | python3 -m json.tool
   ```

   It must print the package and **two** separate fingerprints. If it prints an error, or one long fingerprint, fix the line first.
4. Restart, which stops Taskiem for about 30 seconds:

   ```sh
   sudo docker compose --project-directory /opt/taskiem up -d --force-recreate taskiem
   ```

**Check:** `https://app.taskiem.ng/healthz` says `ok`, and `https://app.taskiem.ng/.well-known/assetlinks.json` shows `app.taskiem.chat` and both fingerprints. Then delete the copy, which holds every secret the settings do: `sudo rm /opt/taskiem/taskiem.env.before`.

## 3. Test on staging

A merge to main reaches staging by itself within 15 minutes of its checks passing. Install a **test build** (`flutter build apk --release`, which connects to staging) and try what is new, on a real phone.

The Play version and a test build cannot be on one phone together: uninstall one before installing the other.

**Check:** what is new works on staging, and main's checks are green on GitHub.

## 4. Release the server

1. See the last version: `git fetch --tags && git tag --sort=-creatordate | head -1`.
2. Tag main with the next one, which releases **everything** merged before it:

   ```sh
   git fetch origin main
   git tag v1.0.2 origin/main
   git push origin v1.0.2
   ```
3. When the tag's checks pass, approve the release on GitHub (Actions › the tag's run › Review deployments › production).
4. The server upgrades itself between 01:00 and 05:00 Lagos time. To do it now, once the run is green: `sudo taskiem-vps update --now`.

An upgrade that is not healthy goes back by itself ([Releases](../vm.md#releases)).

**Check:** `sudo taskiem-vps status` shows the new version and no problems.

## 5. Build the app

Actions › **mobile-release** › Run workflow, on `main`:

- **version:** what people see, such as `1.0.1`. The app has its own numbers: they need not match the server's.
- **code:** a whole number higher than every one uploaded before. The last is in [the listing's table](../store/google-play/listing.md#releases).

Approve it when GitHub asks. Then download the artifact from the run's page and **unzip it**: Play wants the `.aab` inside, not the zip.

**Check:** the run is green, and the file is named `taskiem-VERSION-CODE.aab`.

## 6. Internal testing

1. Play Console › Test and release › Testing › **Internal testing** › Create new release. Upload the `.aab`, write what is new, and roll it out.
2. Install it from the testers' link, on a phone with no test build on it.

**Check**, in the app from Play, on the production server:

- signing in works, with a passkey too;
- a `https://app.taskiem.ng` link in a chat opens the app, not the browser;
- a notification arrives;
- what is new works.

## 7. Production

1. The first time, or when the app does something new, answer Play's questions again from [listing.md](../store/google-play/listing.md): the privacy and account deletion pages, Data safety, Financial features, and the reviewers' sign-in.
2. In Internal testing, choose **Promote release** › Production. Start with some of the people (20%), and raise it when a day passes with nothing wrong.
3. Add the version and code to [the listing's table](../store/google-play/listing.md#releases).

While Google reviews it, `https://app.taskiem.ng` must stay up: the reviewers sign in there.

**Check:** the release says "Available on Google Play", and Android vitals shows no new crashes.

## When something fails

| Symptom | Do |
| --- | --- |
| **The server does not start after a settings change** | Put the copy back and restart: `sudo cp -p /opt/taskiem/taskiem.env.before /opt/taskiem/taskiem.env`, then step 2's restart. `sudo taskiem-vps logs taskiem` names the setting it refused. With no copy, put `#` in front of the line you added |
| `TASKIEM_ANDROID_APP: a certificate's SHA-256 is 32 bytes…` or `TASKIEM_ANDROID_APP is {"package"…` | The line's quotes and commas. Most often the `","` between the two fingerprints is missing (this stopped production on 29 December 2026) |
| Links open the browser, or passkeys fail in the app | Step 2's check. The app from Play is signed with the **app signing** key: its fingerprint must be there, not only the upload key's. Android reads the file when the app is installed: install it again after a change |
| mobile-release: `the production environment has no … secret` | Step 1: the secret is missing, or is under the repository and not the production environment |
| mobile-release: `keystore password was incorrect`, or no key named `upload` | Step 1: the passwords, and the key's name |
| mobile-release is not in Actions | It is offered only once its file is on main |
| Play: the version code has already been used | Run mobile-release again with the next code |
| Play: signed with the wrong key | The bundle must be signed with the upload key Play knows (App integrity shows its fingerprint). If the key is lost, ask Google to reset it there |
| Something new in the app fails for people, and works on staging | Production's server is older than the app: step 4 |
| A bad version is out | Halt the rollout in Play Console. Play never goes back to a lower code: fix it, and release with a higher one |
| `app.taskiem.ng` does not open, and the server is healthy | [DNS runbook](dns.md) |
