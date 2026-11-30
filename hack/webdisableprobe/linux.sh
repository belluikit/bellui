#!/usr/bin/env bash
# linux.sh — drives the probe's three phases with xdotool on an X server of its
# own: in each, a pointer move and a click on the page's button, a click on its
# input, a key and a wheel turn. CEF is found by BELLUI_CEF_DIR.
#
# Usage: ./hack/webdisableprobe/linux.sh BINARY   (from the repository root)
set -euo pipefail
exec .github/scripts/xvfb-run-safe bash -c '
set -u
log=$(mktemp); BELLUI_PLATFORM=x11 BELLUI_SCALE=1 "$0" -auto >"$log" 2>&1 & pid=$!
wait_line() { for _ in $(seq 1 100); do grep -qF "webdisableprobe: $1" "$log" && return; sleep 0.3; done; echo "TIMEOUT $1"; }
for phase in enabled disabled re-enabled; do
	wait_line "phase $phase "
	[[ $(grep "phase $phase " "$log") =~ host=\(([0-9.]+),([0-9.]+) ]]
	win=$(xdotool search --name "Disable probe" | head -1)
	xdotool windowfocus --sync "$win"
	eval "$(xdotool getwindowgeometry --shell "$win")"
	hx=$((X + ${BASH_REMATCH[1]%.*})) hy=$((Y + ${BASH_REMATCH[2]%.*}))
	xdotool mousemove $((hx + 60)) $((hy + 40)) sleep 0.2 mousemove $((hx + 100)) $((hy + 45)) sleep 0.2 click 1 sleep 0.4
	xdotool mousemove $((hx + 100)) $((hy + 110)) sleep 0.2 click 1 sleep 0.4 key 1 sleep 0.3
	xdotool mousemove $((hx + 100)) $((hy + 250)) sleep 0.2 click 5 sleep 0.2 click 5
	wait_line "done $phase"
done
wait $pid; echo "exit $?"
grep webdisableprobe "$log" | grep -E "phase|done|end|FAIL" -B1 | grep -v "^--"
' "$1"
