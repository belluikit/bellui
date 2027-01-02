#!/bin/bash
# Taps the page's field in ioswebviewprobe on a booted simulator, 40 times or as
# often as given, and prints how often an Entry kept the focus it then got (#2302).
#
#   bellui package -os iossimulator --app-id io.bellui.ioswebviewprobe   (in this directory)
#   hack/ioswebviewprobe/handback.sh ioswebviewprobe.app [rounds]
#
# The simulator loses none even without the fix for #2302, where an iPad lost 13 of 60.
# So run it on a device before a change of the focus code goes in: launch the probe
# there with devicectl, and the tap driver with an .xctestrun made for a device.
#
# UDID picks a simulator (default: the first one booted).
set -u
here=$(cd "$(dirname "$0")" && pwd)
app=$1 rounds=${2:-40} id=io.bellui.ioswebviewprobe
keys=$here/../readonlyprobe/simtest/Keys.xcodeproj
udid=${UDID:-$(xcrun simctl list devices booted | awk 'match($0, /[0-9A-F-]{36}/) { print substr($0, RSTART, RLENGTH); exit }')}
[ -n "$udid" ] || { echo "no simulator is booted"; exit 1; }
work=${TMPDIR:-/tmp}/ioswebviewprobe-handback
mkdir -p "$work"
test=(-project "$keys" -scheme UITests -destination "id=$udid" -derivedDataPath "$work/dd" "SYMROOT=$work/build")

xcodebuild build-for-testing "${test[@]}" >"$work/build.log" 2>&1 || { echo "driver build failed: $work/build.log"; exit 1; }
xcrun simctl terminate "$udid" $id 2>/dev/null
xcrun simctl install "$udid" "$app" || exit 1
SIMCTL_CHILD_IOSWEBVIEWPROBE_HANDBACK=$rounds xcrun simctl launch --console-pty "$udid" $id >"$work/app.log" 2>&1 &
launch=$!
trap 'kill $launch 2>/dev/null' EXIT
sleep 6
# Some taps more than rounds: one that comes before the page is ready is lost.
taps=$(for ((i = 0; i < rounds + 5; i++)); do printf 'tap:150:200;'; done)
TEST_RUNNER_APP=$id TEST_RUNNER_KEYS=$taps xcodebuild test-without-building "${test[@]}" >"$work/test.log" 2>&1
awk '/HANDBACK/ { sub(/^.*HANDBACK/, "HANDBACK"); print }' "$work/app.log" | tr -d '\r'
awk '/HANDBACK DONE/ { found = 1 } END { exit !found }' "$work/app.log" || { echo "FAILED: $work/app.log, $work/test.log"; exit 1; }
