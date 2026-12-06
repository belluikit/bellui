#!/usr/bin/env bash
# drive.sh — host-side automation for hack/recreateprobe (#1786).
#
# Checks that one app run fires OnStarted once, across the two ways Android
# can replace the running activity in the same process:
#
#   link       a link back into the running app, started the way Chrome
#              returns from a Custom Tab: VIEW with NEW_TASK|CLEAR_TOP
#              (0x14000000). The URL must arrive once, the activity must not
#              be destroyed (the manifest's singleTop), and the recreations
#              below must not deliver it again.
#   recreate   a configuration change the manifest does not declare (font
#              scale), which destroys and re-creates the activity. The app
#              must keep running: no lifecycle=stopped, no second started.
#   relaunch   Back finishes the activity; a launch then starts the app
#              again. That is a new run: stopped, then started, once each.
#
# Commands:
#   build   build the CLI from this checkout and package the arm64 APK
#   run     install, run the three cases, check them; exits 0 only when
#           every case gave what it should
#
# SERIAL=<adb serial> selects the device when several are attached. The
# device's font scale is read first and put back at the end.
set -euo pipefail

APP=com.trendvidia.recreateprobe
ACT=$APP/org.golang.app.GoNativeActivity
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
adb() { "$SDK/platform-tools/adb" ${SERIAL:+-s "$SERIAL"} "$@"; }
cd "$(dirname "$0")"
RUN="${TMPDIR:-/tmp}/recreateprobe-runs/$(date +%Y%m%d-%H%M%S)"

note() { printf '%s\n' "$*" >&2; }

cmd_build() {
	local cli ndk
	cli=$(mktemp -d)/bellui-cli
	note "building CLI ..."
	(cd ../../cmd/bellui && go build -o "$cli" .)
	ndk=$(find "$SDK/ndk" -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
	note "packaging arm64 APK ..."
	# CGO_LDFLAGS cleared: a host-mac's -Wl,-no_warn_duplicate_libraries is
	# fatal to the NDK's lld.
	# Packaging bumps manifest.pxf's build number; put it back after.
	cp manifest.pxf "${TMPDIR:-/tmp}/$$.manifest.pxf"
	trap 'cp "${TMPDIR:-/tmp}/$$.manifest.pxf" manifest.pxf' RETURN
	CGO_LDFLAGS='' ANDROID_HOME="$SDK" ANDROID_NDK_HOME="$ndk" \
		"$cli" package --target android/arm64 --app-id $APP --name recreateprobe
	ls -la recreateprobe.apk
}

focused() { [[ $(adb shell dumpsys window | awk '/mCurrentFocus/') == *"$APP"* ]]; }

# count PATTERN: lines of the app log matching PATTERN.
count() { adb logcat -d -s 'Bellui:*' | grep -c -- "$1" || true; }

# waitfor PATTERN N: until the app log holds N lines matching PATTERN.
waitfor() {
	local deadline=$((SECONDS + 30))
	while ((SECONDS < deadline)); do
		(($(count "$1") >= $2)) && return 0
		sleep 1
	done
	note "timed out waiting for $2 x '$1'"
	return 1
}

cmd_run() {
	mkdir -p "$RUN"
	note "run directory: $RUN"
	local scale
	scale=$(adb shell settings get system font_scale | tr -d '\r')
	[[ $scale == null ]] && scale=1.0
	note "font_scale was $scale"
	# shellcheck disable=SC2064
	trap "adb shell settings put system font_scale $scale; adb shell am force-stop $APP" EXIT

	adb install -r recreateprobe.apk >/dev/null
	adb shell input keyevent KEYCODE_WAKEUP
	adb shell am force-stop $APP
	adb logcat -b all -c
	adb shell am start -n $ACT >/dev/null
	waitfor 'lifecycle=foreground' 1
	waitfor 'tick=' 1
	focused || { note "FAIL the probe does not have focus"; exit 1; }

	note "--- link"
	adb shell am start -W -a android.intent.action.VIEW -f 0x14000000 \
		-d 'recreateprobe://cb?x=1#code=abc' $APP >/dev/null
	waitfor 'url=recreateprobe://cb' 1
	sleep 2
	adb logcat -d -b events | awk '/recreateprobe/ && /wm_(create|destroy|finish|new_intent)_activity/' >"$RUN/link-activities.log" || true

	note "--- recreate"
	adb shell settings put system font_scale 1.3
	sleep 4
	adb shell settings put system font_scale "$scale"
	sleep 4
	focused || { note "FAIL the probe lost focus after the recreation"; exit 1; }
	local ticks
	ticks=$(count 'tick=')
	sleep 3
	adb logcat -d -s 'Bellui:*' >"$RUN/before-relaunch.log"

	note "--- relaunch"
	focused || { note "FAIL the probe does not have focus before Back"; exit 1; }
	adb shell input keyevent KEYCODE_BACK
	waitfor 'lifecycle=stopped' 1 || true
	adb shell am start -n $ACT >/dev/null
	waitfor 'lifecycle=started' 2 || true
	sleep 2

	adb logcat -d -s 'Bellui:*' >"$RUN/app.log"
	adb logcat -d -b events | awk '/recreateprobe/ && /wm_(create|destroy|finish|new_intent)_activity|wm_relaunch/' >"$RUN/activities.log" || true
	grep -o 'recreateprobe \(lifecycle\|url\)=.*' "$RUN/app.log" | tee "$RUN/results.txt" >&2
	note "--- activities"
	cat "$RUN/activities.log" >&2

	local fail=0
	pass() { note "PASS $1"; }
	failed() { note "FAIL $1"; fail=1; }
	b=$RUN/before-relaunch.log
	urls=$(grep -c 'url=recreateprobe://cb' "$b" || true)
	if grep -q 'url=recreateprobe://cb?x=1#code=abc' "$b"; then pass "link: URL arrived with its fragment"; else failed "link: no url line"; fi
	# A re-created activity still holds the link's intent; it must not be
	# delivered again.
	if ((urls == 1)); then pass "link: delivered once across the recreations"; else failed "link: delivered $urls times"; fi
	l=$RUN/link-activities.log
	if ! grep -q 'wm_destroy_activity' "$l" && (($(grep -c 'wm_create_activity' "$l") == 1)); then
		pass "link: the running activity was kept (one create, no destroy)"
	else
		failed "link: the activity was re-created: $(tr '\n' ' ' <"$l")"
	fi
	if (($(grep -c 'lifecycle=started' "$b") == 1)); then pass "one started before the relaunch"; else failed "started fired $(grep -c 'lifecycle=started' "$b") times before the relaunch"; fi
	if ! grep -q 'lifecycle=stopped' "$b"; then pass "no stopped while the app ran"; else failed "stopped fired while the app ran"; fi
	if (($(count 'tick=') > ticks)); then pass "ticks kept counting after the recreation"; else failed "ticks stopped after the recreation"; fi
	if (($(grep -c 'lifecycle=stopped' "$RUN/app.log") == 1)) && (($(grep -c 'lifecycle=started' "$RUN/app.log") == 2)); then
		pass "relaunch: stopped once, then started again"
	else
		failed "relaunch: want 1 stopped and 2 started in all, got $(grep -c 'lifecycle=stopped' "$RUN/app.log") and $(grep -c 'lifecycle=started' "$RUN/app.log")"
	fi
	if ((fail == 0)); then note "ALL PASS"; else note "FAILED"; fi
	return $fail
}

case "${1:-}" in
build) cmd_build ;;
run) cmd_run ;;
*)
	note "usage: $0 {build|run}"
	exit 2
	;;
esac
