#!/bin/sh
# Builds the examples for the boards and for WASM, to check that each
# compiles and fits. Name boards (or wasm) to build for those only, as the
# CI does, a job for each. JOBS builds run at once, by default one for
# each processor: TinyGo optimizes a whole program on one thread.
#
# One board of each chip builds every example. The others build only a
# few, for what differs between boards of a chip is their hardware
# package, screen and flash: FULL=1 builds every example for them too.
set -eu
cd "$(dirname "$0")/.."
script="$(pwd)/scripts/smoketest.sh"
TINYGO=${TINYGO:-tinygo}
export TINYGO

# One build, run by the list below: --build target example.
if [ "${1:-}" = --build ]; then
 target=$2 example=$3
 tags=
 if [ "$example" = benchmark ]; then tags=ikaten_benchmark; fi
 if [ "$target" = wasm ]; then
  set -- -target wasm -o "build/smoke/$example.wasm"
 else
  set -- -target "./targets/$target.json" -size short -o "build/smoke/$example-$target.elf"
 fi
 log=build/smoke/log/$example-$target.log
 if "$TINYGO" build "$@" -tags "$tags" "./examples/$example" >"$log" 2>&1; then
  # One write, so that builds running at once do not mix their lines.
  printf 'Built %s for %s\n%s\n' "$example" "$target" "$(cat "$log")"
  exit 0
 fi
 printf 'FAILED: %s for %s\n%s\n' "$example" "$target" "$(cat "$log")" >&2
 exit 1
fi

boards="badge esp32s3 esp32 esp32-3248s035c-s3 esp32-3248s035c esp32-2432s028r-s3 esp32-2432s028r pico gopher-badge gopher-board"
examples="bounce assets snake flappy blocks dungeon shooter kart uboat tank train air fish bomb jump buri burippy golf burinet all"
# These are drawn for 240 by 240 only. ESP32 (without S3) has too little
# memory for them, so they are not built for it.
only240="dungeon shooter kart uboat tank train air fish bomb jump buri burippy golf burinet all"
# The boards that build every example: one for the ESP32-S3, one for the
# ESP32 and one for the RP2040, whose 8 MB of flash hold the launcher.
full="badge esp32 gopher-badge"
# What the other boards build: the simplest game, the two probes of the
# hardware, the benchmark build, and the largest programs: drawprobe in
# RAM, blocks and flappy on the ESP32, tank alone and the launcher.
few="bounce probe drawprobe benchmark blocks flappy tank all"

list() {
 for target in "$@"; do
  if [ "$target" = wasm ]; then
   for example in $examples benchmark; do echo "$target $example"; done
   continue
  fi
  if [ ! -f "targets/$target.json" ]; then
   echo "no such board: $target" >&2
   exit 2
  fi
  chosen="$examples probe drawprobe benchmark"
  case " $full " in *" $target "*) ;; *) [ "${FULL:-}" = 1 ] || chosen=$few;; esac
  for example in $chosen; do
   case "$target" in esp32 | esp32-3248s035c | esp32-2432s028r)
    case " $only240 " in *" $example "*) echo "Skipping $example for $target (240x240 only)" >&2; continue;; esac
   esac
   # The launcher holds every game's images, about 3 MB, more than these
   # boards' 2 MB of flash. Each game still builds for them on its own.
   if [ "$example" = all ] && { [ "$target" = pico ] || [ "$target" = gopher-board ]; }; then
    echo "Skipping $example for $target (2 MB flash)" >&2
    continue
   fi
   echo "$target $example"
  done
 done
}

if [ $# -eq 0 ]; then
 set -- $boards wasm
fi
mkdir -p build/smoke/log
builds=$(list "$@")
n=$(printf '%s\n' "$builds" | grep -c .)
JOBS=${JOBS:-$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 2)}
echo "Building $n programs, $JOBS at a time"
# xargs goes on with the other builds when one fails, and then fails.
if printf '%s\n' "$builds" | xargs -P "$JOBS" -L 1 sh "$script" --build; then
 echo "smoketest passed: $n builds"
else
 echo "smoketest failed" >&2
 exit 1
fi
