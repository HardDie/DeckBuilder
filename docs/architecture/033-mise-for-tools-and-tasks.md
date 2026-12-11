# 33. mise for tools and tasks

* **Status:** Accepted
* **Date:** 2026-12-11
* **Authors:** @HardDie

---

## Context

1. A Makefile ran every developer command and the CI builds.
2. Tool versions lived in several places.
   1. Go in both workflows (`setup-go`).
   2. Node and yarn in the release workflow.
   3. The Wails CLI came from `go install`, matched to `go.mod` by hand.
   4. golangci-lint and gosec came from install scripts at their latest version.
3. Developers installed the same tools by hand, at whatever version they had.
4. A single `go test` needed `eval "$(make -s cgo-env)"` first.
5. On Windows, make ran from MSYS2 or from the runner's own make.

## Considered options

1. **Keep the Makefile**
   1. Lost. Tool versions stay scattered and unpinned.
2. **Makefile plus a mise shim**
   1. Lost. Two ways to run each command.
3. **mise for tools and tasks; no Makefile**
   1. Won. One file pins every tool and holds every task.

## Decision

Use option 3.

1. `mise.toml` at the repo root.
   1. `[tools]`: Go, Node 22, yarn 1, the Wails CLI, golangci-lint, gosec.
   2. `[env]`: `CGO_ENABLED`, `CGO_CFLAGS`, `CGO_LDFLAGS` for the static C libraries.
   3. `[tasks]`: one task per former make target.
2. The Makefile and `third_party/deps.mk` are removed.
3. Tasks run in bash.
   1. Each task sets `shell`; mise ignores a project-wide shell setting.
   2. macOS bash is 3.2, so tasks avoid newer bash features.
   3. On Windows, mise runs from the MSYS2 MINGW64 shell.
4. The C libraries ([ADR 028](028-third-party-c-libraries.md)).
   1. `mise run deps` runs `third_party/deps.sh`.
   2. It keeps the checksum markers: content, not file times.
   3. `DEPS_DIR` keeps the old layout: `build/third_party/<os>_<arch>`.
   4. The minimum macOS moved to `third_party/MACOS_MIN`.
   5. `lib.sh` and `mise.toml` both read that file.
5. Go tools build without cgo (`install_env`).
   1. `[env]` names `libwebp.a`, which a fresh checkout does not have yet.
   2. The Wails CLI and gosec need no cgo.
6. The Wails CLI version must match `go.mod`.
   1. `mise run update` sets it with `mise use`.
   2. The release workflow fails if they differ.
7. Wails flags come from `scripts/wails-env.sh`.
   1. `-tags webkit2_41` where WebKitGTK is 4.1.
   2. The version stamp; `BUILD_VERSION` overrides it.
8. Arguments that were make variables are task arguments.
   1. `mise run measure <game folder>`, not `GAME=`.
   2. `mise run build -- -skipbindings -platform …`, not `WAILS_BUILD_ARGS`.
   3. `VITE_PERF=1 mise run build`, not `PERF=1`.
9. CI uses `jdx/mise-action`.
   1. It installs and caches the tools from `mise.toml`.
   2. `setup-go`, `setup-node`, and the yarn and Wails installs are gone.
   3. cmake, nasm, and the MSYS2 packages stay OS packages.

## Consequences

### Positive

1. One file pins every tool; local builds and CI match.
2. A shell with `mise activate` runs `go test` with the cgo flags set.
3. `mise tasks` lists every task with its description.

### Negative and risks

1. Developers need mise.
2. Windows tasks need bash on `PATH`: the MSYS2 shell.
3. The Windows release path is checked only by a tagged CI run.
4. gosec builds from source on install (about 1 min, then cached).

### Neutral

1. cmake and nasm are still installed by hand or by the OS.
2. `.golangci.yaml` is still in the v1 format; golangci-lint 2 refuses it.
