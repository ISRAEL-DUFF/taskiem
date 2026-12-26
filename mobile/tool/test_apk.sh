#!/usr/bin/env bash
# Builds a test app (a release APK to try on a phone) signed with the fixed
# test key, so each test app installs over the last one whichever machine
# built it. See README.md, "Test apps".
#
#   TASKIEM_TEST_SIGNING_KEY       the test key store, base64 (taskiem-test.jks)
#   TASKIEM_TEST_SIGNING_PASSWORD  its password (the store's and the key's)
#
# Usage: tool/test_apk.sh OUT.apk   (run from mobile/)
#
# The test key is not the Play upload key: Play refuses an app signed with
# it, and the upload key is never used for test apps.
set -euo pipefail

out=${1:?usage: tool/test_apk.sh OUT.apk}
# The test key's certificate, so a wrong key is caught before a phone
# refuses the app.
want="B9:64:03:47:49:B6:44:3B:E0:E1:45:F1:6A:7F:90:1A:35:26:57:84:E1:31:DB:74:4A:48:2D:C3:E8:98:00:FA"

: "${TASKIEM_TEST_SIGNING_KEY:?not set: the test key store, base64 (README.md, Test apps)}"
: "${TASKIEM_TEST_SIGNING_PASSWORD:?not set: the password of the test key (README.md, Test apps)}"
if [ -e android/key.properties ]; then
  echo "android/key.properties is here: it would sign with the Play upload key instead; move it away first" >&2
  exit 1
fi

dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
printf '%s' "$TASKIEM_TEST_SIGNING_KEY" | base64 -d > "$dir/taskiem-test.jks"
got=$(keytool -list -keystore "$dir/taskiem-test.jks" -storepass "$TASKIEM_TEST_SIGNING_PASSWORD" -alias taskiem-test 2>/dev/null |
  sed -n 's/.*(SHA-256): //p' || true)
if [ "$got" != "$want" ]; then
  echo "TASKIEM_TEST_SIGNING_KEY is not the test key (or the password is wrong)" >&2
  exit 1
fi

sha=$(git rev-parse --short=8 HEAD)
TASKIEM_UPLOAD_STORE_FILE="$dir/taskiem-test.jks" \
TASKIEM_UPLOAD_STORE_PASSWORD="$TASKIEM_TEST_SIGNING_PASSWORD" \
TASKIEM_UPLOAD_KEY_ALIAS=taskiem-test \
TASKIEM_UPLOAD_KEY_PASSWORD="$TASKIEM_TEST_SIGNING_PASSWORD" \
  flutter build apk --release --dart-define=TASKIEM_APP_VERSION="0.1.0+$sha"
cp build/app/outputs/flutter-apk/app-release.apk "$out"
echo "$out: $(sha256sum "$out" | cut -c1-64), signed with the test key"
