# Sourced by the Wails tasks in mise.toml. Sets:
#   WAILS_TAGS  -tags webkit2_41 where WebKitGTK is 4.1 (Ubuntu 24.04+), else empty.
#   LDFLAGS     the version stamp: an exact git tag, or the short commit (pkg/version).
# BUILD_VERSION in the environment overrides the stamp.
WAILS_TAGS=""
if command -v pkg-config >/dev/null 2>&1 && pkg-config --exists webkit2gtk-4.1 2>/dev/null; then
  WAILS_TAGS="-tags webkit2_41"
fi
BUILD_VERSION=${BUILD_VERSION:-$(go run ./pkg/version/cmd/version 2>/dev/null || echo dev)}
LDFLAGS="-X github.com/HardDie/DeckBuilder/pkg/version.Build=$BUILD_VERSION"
