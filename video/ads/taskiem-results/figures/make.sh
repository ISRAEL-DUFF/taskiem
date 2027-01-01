#!/bin/sh
# Every figure and paper of the film, from the app's own code: sh make.sh <out>
# (class.json and the maths ones are kept here, for mobile/test/film_results_test.dart).
set -e
here=$(cd "$(dirname "$0")" && pwd); out=$(mkdir -p "$1" && cd "$1" && pwd); cd "$here/../../../.."
a=engine/schools/zz_film_test.go b=engine/publicweb/zz_film_test.go; trap 'rm -f "$a" "$b"' EXIT
cp "$here/class_test.go.txt" $a; cp "$here/family_test.go.txt" $b; rm -f "$out/pages.done"
node "$here/marks.cjs" "$out"
FILM_OUT="$out" go test -count=1 ./engine/schools -run TestFilmClass
cp "$out/class.json" "$out/maths-before.json" "$out/maths-after.json" "$here/"
FILM_OUT="$out" go test -count=1 ./engine/publicweb -run TestFilmPages & node "$here/pages.cjs" "$out"; wait
pdftoppm -r 300 -png -singlefile "$out/card.pdf" "$out/card"
