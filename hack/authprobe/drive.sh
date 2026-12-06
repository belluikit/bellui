#!/usr/bin/env bash
# drive.sh — host-side automation for hack/authprobe (#1776).
#
# Runs Sign in with Apple's web flow on an Android device against fakeapple
# and checks every attempt:
#
#   1 ok    Authenticate returns the fake user, its code and a verified token
#   2 back  the driver presses Back on the fake Apple page: ErrCancelled
#   3 deny  Apple answers user_cancelled_authorize: ErrCancelled
#   4 ok    a second sign-in works after a cancelled one
#
# and that the app's own URL handler never got a return URL (no LEAK line).
#
# Commands:
#   build   build the CLI from this checkout (it embeds the local dex) and
#           package the arm64 APK
#   run     install, start fakeapple, run the attempts, check them; exits 0
#           only when every attempt gave what it should
#
# SERIAL=<adb serial> selects the device when several are attached. The device
# reaches fakeapple at localhost:8765 through adb reverse.
set -euo pipefail

APP=com.trendvidia.authprobe
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
adb() { "$SDK/platform-tools/adb" ${SERIAL:+-s "$SERIAL"} "$@"; }
cd "$(dirname "$0")"
ROOT=$(cd ../.. && pwd)
RUN="${TMPDIR:-/tmp}/authprobe-runs/$(date +%Y%m%d-%H%M%S)"

note() { printf '%s\n' "$*" >&2; }

cmd_build() {
	local cli
	cli=$(mktemp -d)/bellui-cli
	note "building CLI (embeds the local dex) ..."
	(cd ../../cmd/bellui && go build -o "$cli" .)
	note "packaging arm64 APK ..."
	# CGO_LDFLAGS cleared: a host-mac's -Wl,-no_warn_duplicate_libraries is
	# fatal to the NDK's lld.
	local ndk
	ndk=$(find "$SDK/ndk" -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
	CGO_LDFLAGS='' ANDROID_HOME="$SDK" ANDROID_NDK_HOME="$ndk" \
		"$cli" package --target android/arm64 --app-id $APP --name authprobe
	ls -la authprobe.apk
}

focus() { adb shell dumpsys window | awk '/mCurrentFocus/'; }

cmd_run() {
	mkdir -p "$RUN"
	note "run directory: $RUN"
	adb install -r authprobe.apk >/dev/null
	(cd fakeapple && go build -o "$RUN/fakeapple" .)
	# exec: $! is then fakeapple itself, so the trap's kill stops it. A
	# waiting subshell would put off the signal until its child exited.
	(cd "$ROOT" && exec "$RUN/fakeapple" >"$RUN/fakeapple.log" 2>&1) &
	local srv=$!
	# Expanded now: srv is local, and gone when the EXIT trap runs.
	# shellcheck disable=SC2064
	trap "kill $srv 2>/dev/null; adb reverse --remove tcp:8765 >/dev/null 2>&1 || true; adb shell am force-stop $APP >/dev/null 2>&1 || true" EXIT
	adb reverse tcp:8765 tcp:8765 >/dev/null
	adb shell input keyevent KEYCODE_WAKEUP
	adb shell am force-stop $APP
	# Every buffer: activities.log reads the events buffer, which a plain
	# -c leaves holding earlier runs.
	adb logcat -b all -c
	adb shell monkey -p $APP -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1

	# Wait for DONE; press Back once on the fake Apple page of the back
	# attempt, and only when the Custom Tab has focus.
	local pressed=0 deadline=$((SECONDS + 180))
	while ((SECONDS < deadline)); do
		adb logcat -d -s 'Bellui:*' >"$RUN/app.log"
		if grep -q 'AUTHPROBE DONE' "$RUN/app.log"; then break; fi
		if ((pressed == 0)) && grep -q 'authorize attempt=[0-9]* mode=back' "$RUN/fakeapple.log"; then
			sleep 2
			if [[ $(focus) == *CustomTabActivity* ]]; then
				note "back attempt: Custom Tab has focus, pressing Back"
				adb shell input keyevent KEYCODE_BACK
				pressed=1
			fi
		fi
		sleep 1
	done
	adb logcat -d -b events | awk '/authprobe|CustomTabActivity/ && /wm_(create|destroy|finish)_activity/' >"$RUN/activities.log" || true

	note "--- app"
	grep -o 'AUTHPROBE .*' "$RUN/app.log" | tee "$RUN/results.txt" >&2
	note "--- fakeapple"
	grep -o 'FAKEAPPLE .*' "$RUN/fakeapple.log" | cut -c1-160 >&2

	local fail=0
	check() {
		if grep -q -- "$2" "$RUN/results.txt"; then note "PASS $1"; else note "FAIL $1: no line matching '$2'"; fail=1; fi
	}
	check "attempt 1 ok" 'RESULT 1 mode=ok ok sub=probe-user code=code-1 token=true'
	check "attempt 2 back" 'RESULT 2 mode=back cancelled'
	check "attempt 3 deny" 'RESULT 3 mode=deny cancelled'
	check "attempt 4 ok" 'RESULT 4 mode=ok ok sub=probe-user code=code-4 token=true'
	check "finished" 'AUTHPROBE DONE'
	if grep -q 'LEAK' "$RUN/results.txt"; then note "FAIL a return URL reached the app's URL handler"; fail=1; else note "PASS no LEAK"; fi
	if grep -q 'BAD REQUEST' "$RUN/fakeapple.log"; then note "FAIL fakeapple refused a request"; fail=1; fi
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
