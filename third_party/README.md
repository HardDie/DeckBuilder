# third_party

Every C library the app links, and how it is built.
See [ADR 028](../docs/architecture/028-third-party-c-libraries.md).

## Libraries

| Library | Version | Used by | Built with |
|---|---|---|---|
| libjpeg-turbo | 3.2.0 | sheet JPEG encode (`github.com/pixiv/go-libjpeg`) | cmake (+ nasm on x86) |
| libwebp | 1.6.0 | stored images (`internal/images/webp`, ADR 027) | its `makefile.unix` |
| stb_image_resize2 | 2.18 | sheet resize (`third_party/stbresize`) | none: a Go package; cgo compiles the vendored header |

## How it works

1. `mise run deps` (every cgo task depends on it) runs `deps.sh`, which builds into `build/third_party/<os>_<arch>/`.
   1. macOS is always `darwin_universal`: an arm64 and an x86_64 build joined with `lipo`.
   2. macOS objects target 13.0, the app's minimum (the `MACOS_MIN` file; keep `Info.plist` in step).
2. Each tarball is downloaded once into `build/third_party/downloads` and checked against `SHA256`.
3. Only static archives are built: no shared libraries, tools, or tests.
4. A library is rebuilt when its `build.sh`, `VERSION`, `lib.sh`, or `MACOS_MIN` changes in content.
5. `mise.toml` `[env]` sets `CGO_ENABLED`, `CGO_CFLAGS`, and `CGO_LDFLAGS` for every task.
   1. libjpeg is linked as `-ljpeg` (go-libjpeg asks for it) from a folder that holds only `libjpeg.a`.
   2. libwebp is linked by path.
6. For one `go test`: a shell with `mise activate` has the flags, or use `mise exec -- go test …`.

## Bump a version

1. Edit `VERSION`: the new version and the tarball's sha256 (`shasum -a 256` or `sha256sum`).
2. Run `mise run deps`; the library rebuilds because its `VERSION` changed.
3. Run `mise run test`, and for libjpeg the render goldens.

## Add a library

1. A folder with `VERSION` (`VERSION`, `SHA256`, `URL`) and `build.sh`.
2. `build.sh` sources `lib.sh`, defines `build_one <src> <out> <arch>`, and calls `build_all "$1"`.
3. Add its name to the loop in `deps.sh` and its archives to `CGO_LDFLAGS` in `mise.toml`.
