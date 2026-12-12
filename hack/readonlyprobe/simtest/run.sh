#!/bin/bash
# Presses a hardware keyboard's keys in readonlyprobe on a booted iPad or iPhone
# simulator and prints, after each step, the state the probe logged (#1927).
#
#   hack/readonlyprobe/simtest/run.sh readonlyprobe.app other "text:abc;cmd+a;cmd+c;right;cmd+v"
#
# The second argument is the field that has the focus at the start: entry, rich,
# other, password or multi. The first two are read-only unless EDITABLE=1 is set.
# Keys.swift lists the steps. Package the probe first, in its directory:
#
#   bellui package -os iossimulator --app-id io.bellui.readonlyprobe
#
# UDID picks a simulator (default: the first one booted). TARGETS=1 also prints
# the centre of each field in points.
set -u
here=$(cd "$(dirname "$0")" && pwd)
app=$1 field=$2 keys=$3
id=io.bellui.readonlyprobe
udid=${UDID:-$(xcrun simctl list devices booted | awk 'match($0, /[0-9A-F-]{36}/) { print substr($0, RSTART, RLENGTH); exit }')}
[ -n "$udid" ] || { echo "no simulator is booted"; exit 1; }
work=${TMPDIR:-/tmp}/readonlyprobe-simtest
mkdir -p "$work"

xcodebuild build-for-testing -project "$here/Keys.xcodeproj" -scheme UITests -destination "id=$udid" \
	-derivedDataPath "$work/dd" SYMROOT="$work/build" >"$work/build.log" 2>&1 || { echo "driver build failed: $work/build.log"; exit 1; }
xcrun simctl terminate "$udid" $id 2>/dev/null
xcrun simctl install "$udid" "$app" || exit 1
# What an earlier run copied would bring up the "Allow Paste" alert, so the probe
# does not log the clipboard here. Paste into a field to see what was copied.
export SIMCTL_CHILD_READONLYPROBE_NOCLIP=1
export SIMCTL_CHILD_READONLYPROBE_FOCUS=$field
export SIMCTL_CHILD_READONLYPROBE_EDITABLE=${EDITABLE:-}
xcrun simctl launch --console-pty "$udid" $id >"$work/app.log" 2>&1 &
launch=$!
trap 'kill $launch 2>/dev/null' EXIT
sleep 10 # the keyboard has to be up, or the first keys are lost
TEST_RUNNER_KEYS=$keys xcodebuild test-without-building -project "$here/Keys.xcodeproj" -scheme UITests \
	-destination "id=$udid" -derivedDataPath "$work/dd" SYMROOT="$work/build" >"$work/test.log" 2>&1
status=$?

tr -d '\r' <"$work/app.log" | sed 's/^.*Bellui: //' >"$work/probe.log"
if [ -n "${TARGETS:-}" ]; then
	scale=$(xcrun simctl io "$udid" enumerate | awk '/UI Scale:|Preferred UI Scale:/ { print $NF + 0; exit }')
	awk -v s="${scale:-2}" '/target/ { sub("x=", "", $(NF-1)); sub("y=", "", $NF); printf "%-10s %.0f:%.0f\n", $5, $(NF-1) / s, $NF / s }' "$work/probe.log"
fi
{ awk '/^KEYS/ { print substr($0, 6) }' "$work/test.log"; awk '/focus=/' "$work/probe.log"; } | sort -s -k1,2 | awk '
	/ focus=/ { state = substr($0, index($0, "focus=")); sub(/ bottom=.*/, "", state); sub(/ clip=""/, "", state); next }
	{ sub(/^.* done /, ""); if ($0 !~ /^wait/) printf "%-16s %s\n", $0, state }'
awk '/cancel-button/ && /Tap / { print "!! a system alert was up and was dismissed"; exit }' "$work/test.log"
[ $status = 0 ] || { echo "FAILED: $work/test.log"; exit 1; }
