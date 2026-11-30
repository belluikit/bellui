#!/usr/bin/env bash
# android.sh — drives the probe's three phases over adb: in each, a tap on the
# page's button and on its input, a swipe over it, and a key. It prints the
# probe's lines; in the disabled phase only "ticks" and "evals" may move.
#
# SERIAL=<adb serial> selects the device. Usage: android.sh APK
set -euo pipefail
APP=com.trendvidia.webdisableprobe
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
adb() { "$SDK/platform-tools/adb" ${SERIAL:+-s "$SERIAL"} "$@"; }
lines() { adb logcat -d -s 'Bellui:*' | grep -o 'webdisableprobe: .*' || true; }
wait_line() {
	for _ in $(seq 1 60); do
		lines | grep -qF "webdisableprobe: $1" && return 0
		sleep 0.5
	done
	echo "TIMEOUT: $1" >&2
	return 1
}
focused() { adb shell dumpsys window | grep mCurrentFocus | grep -qE "$APP|BelluiWebViewPanel"; }
guard() { focused || { echo "another app has the focus: stopping" >&2; exit 1; }; }

adb install -r "$1" >/dev/null
adb logcat -c
adb shell setprop log.tag.BelluiWebView DEBUG
adb shell am start -W -n $APP/org.golang.app.GoNativeActivity >/dev/null
for phase in enabled disabled re-enabled; do
	wait_line "phase $phase "
	frame=$(adb shell dumpsys window windows | awk '/Window #.*BelluiWebViewPanel/{f=1} f && match($0, / frame=\[[0-9]+,[0-9]+\]\[[0-9]+,[0-9]+\]/) && !done {print substr($0, RSTART, RLENGTH); done=1}')
	[[ $frame =~ \[([0-9]+),([0-9]+)\]\[([0-9]+),([0-9]+)\] ]] || { echo "no panel frame" >&2; exit 1; }
	x=${BASH_REMATCH[1]} y=${BASH_REMATCH[2]} x2=${BASH_REMATCH[3]}
	s=$(adb shell wm density | grep -oE '[0-9]+' | tail -1)
	px() { echo $(($1 * s / 160)); }
	echo "== $phase panel $frame density $s"
	guard; adb shell input tap $((x + $(px 100))) $((y + $(px 45)))
	sleep 1
	guard; adb shell input tap $((x + $(px 100))) $((y + $(px 110)))
	sleep 2
	guard; adb shell input keyevent KEYCODE_1
	guard; adb shell input swipe $(((x + x2) / 2)) $((y + $(px 250))) $(((x + x2) / 2)) $((y + $(px 130))) 300
	sleep 1
	adb shell dumpsys input_method | grep -oE 'mInputShown=(true|false)' | head -1
	wait_line "done $phase"
done
wait_line "end "
lines | grep -E 'phase|done|end' -B1 | grep -vE '^--'
adb logcat -d -s 'BelluiWebView:*' | grep -E 'setInput|refused|demote|promote' || true
adb shell am force-stop $APP
