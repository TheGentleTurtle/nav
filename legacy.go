package main

// Only replace or remove byte-for-byte known wrapper bodies.
const legacyShellWrapper = `# --- nav - terminal directory navigator ---
nav() {
  if [ $# -gt 0 ]; then
    command nav "$@"
    return
  fi
  local dir
  dir="$(NAV_WRAPPED=1 command nav)"
  if [ -n "$dir" ] && [ -d "$dir" ]; then
    cd "$dir"
  fi
}
# --- end nav ---`

const legacyFishWrapper = `# --- nav - terminal directory navigator ---
function nav
    if test (count $argv) -gt 0
        command nav $argv
        return
    end
    set -l dir (env NAV_WRAPPED=1 nav)
    if test -n "$dir"; and test -d "$dir"
        cd "$dir"
    end
end
# --- end nav ---`

const rawShellWrapper = `# --- nav - terminal directory navigator ---
nav() {
  if [ $# -gt 0 ]; then
    command nav "$@"
    return
  fi
  local dir
  dir="$(NAV_WRAPPED=1 NAV_OUTPUT=raw command nav && printf .)" || return $?
  dir=${dir%.}
  [ -n "$dir" ] || return 0
  [ -d "$dir" ] && builtin cd -- "$dir"
}
# --- end nav ---`

const rawFishWrapper = `# --- nav - terminal directory navigator ---
function nav
    if test (count $argv) -gt 0
        command nav $argv
        return
    end
    set -l dir (env NAV_WRAPPED=1 NAV_OUTPUT=raw nav | string collect -N)
    set -l rc $pipestatus[1]
    test "$rc" = 0; or return $rc
    test -n "$dir"; or return 0
    test -d "$dir"; and builtin cd -- "$dir"
end
# --- end nav ---`
