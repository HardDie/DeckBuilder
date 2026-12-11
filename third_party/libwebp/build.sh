#!/bin/sh
# libwebp: the stored image format (ADR 027). Static libwebp.a and libsharpyuv.a.
# Built with libwebp's makefile.unix, so it needs only make and a C compiler.
# Setting EXTRA_FLAGS replaces the makefile's defaults: no threads (one image per
# call, and no pthread or winpthread to link), no PNG/JPEG/TIFF tool dependencies.
# Usage: build.sh <prefix>
dir=$(cd "$(dirname "$0")" && pwd)
NAME=libwebp
. "$dir/VERSION"
. "$dir/../lib.sh"
need make
need curl

build_one() {
  src=$1 out=$2 arch=$3
  flags=""
  case "$(uname -s)" in
    Linux) flags="-fPIC" ;;
  esac
  if [ -n "$arch" ]; then
    flags="-arch $arch -mmacosx-version-min=$MACOS_MIN"
  fi
  case "$(uname -s)" in
    MINGW* | MSYS* | CYGWIN*) cc=gcc ;;
    *) cc=${CC:-cc} ;;
  esac
  # makefile.unix never builds the AVX2 files, but lossless.c calls their init
  # whenever the compiler targets AVX2 (a -march default, for one): build them here.
  # On x86_64 they get -mavx2 and run only on a CPU that has it, as in libwebp's CMake.
  # Elsewhere they compile to empty stubs.
  avx2=""
  case "${arch:-$(uname -m)}" in
    x86_64 | amd64) avx2="-mavx2" flags="$flags -DWEBP_HAVE_AVX2" ;;
  esac
  make -C "$src" -f makefile.unix -j"$(jobs)" CC="$cc" EXTRA_FLAGS="$flags" \
    src/libwebp.a sharpyuv/libsharpyuv.a >/dev/null
  for f in lossless_avx2 lossless_enc_avx2; do
    # shellcheck disable=SC2086 # flags and avx2 are word lists.
    $cc -O3 -DNDEBUG $flags $avx2 -I"$src" -c "$src/src/dsp/$f.c" -o "$src/src/dsp/$f.o"
  done
  ar r "$src/src/libwebp.a" "$src/src/dsp/lossless_avx2.o" "$src/src/dsp/lossless_enc_avx2.o"
  mkdir -p "$out/lib" "$out/include/webp"
  cp "$src/src/libwebp.a" "$src/sharpyuv/libsharpyuv.a" "$out/lib/"
  # makefile.unix archives with "ar r"; the index lets every linker read them.
  ranlib "$out/lib/libwebp.a" "$out/lib/libsharpyuv.a"
  cp "$src/src/webp/decode.h" "$src/src/webp/encode.h" "$src/src/webp/types.h" "$out/include/webp/"
}

build_all "$1"
