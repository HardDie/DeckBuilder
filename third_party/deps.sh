#!/usr/bin/env bash
# Builds the static C libraries (ADR 028) into $DEPS_DIR: `mise run deps`.
# mise.toml sets DEPS_DIR and the cgo flags that link these libraries.
#
# A library is rebuilt when the checksum of its build inputs changes.
# Content, not file times: a CI cache restores old times next to a fresh checkout.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${DEPS_DIR:?run it through mise: mise run deps}"

for lib in libjpeg-turbo libwebp; do
  sum=$(cat third_party/MACOS_MIN third_party/lib.sh "third_party/$lib/build.sh" "third_party/$lib/VERSION" |
    cksum | cut -d' ' -f1)
  stamp="$DEPS_DIR/.built-$lib-$sum"
  if [ -f "$stamp" ]; then
    continue
  fi
  rm -f "$DEPS_DIR/.built-$lib-"*
  "third_party/$lib/build.sh" "$DEPS_DIR" >&2
  touch "$stamp"
done
