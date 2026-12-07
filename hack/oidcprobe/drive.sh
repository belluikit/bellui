#!/usr/bin/env bash
# drive.sh — host-side automation for hack/oidcprobe (#1049).
#
# Signs in on a phone with a real Keycloak (Docker), through the browser flow
# a provider without a sheet of the platform's own takes, and checks every
# attempt of main.go's plan:
#
#   1 back   close the browser: ErrCancelled
#   2 login  sign in on Keycloak's form: a verified token whose sub is the
#            Keycloak user's id
#   3 sso    Keycloak redirects at once on its session: verified token again
#
# Each run starts with the user's Keycloak sessions ended (kc-logout), so the
# first two attempts show the form.
#
# and that the app's own URL handler never got the return URL (no LEAK line).
#
# Commands:
#   kc-up            start Keycloak on :8080 with realm.json, wait until ready
#   kc-down          stop and remove the container
#   kc-logout        end the probe user's Keycloak sessions (before an iPad
#                    run too)
#   android-build    build the CLI from this checkout, package the arm64 APK
#   android-run      install, run the plan, type on the form, check; exits 0
#                    only when every attempt gave what it should
#   ios-build HOST   package for iOS with the issuer at http://HOST:8080
#   android-https-build
#                    as android-build, with the redirect
#                    https://daysong.app/oidcprobe/cb (#1792), signed with the
#                    local key ~/.android/bellui-oidcprobe.jks (never
#                    gomobile's published debug key, which would let any
#                    app verify for the domain). daysong.app named the probe
#                    only for the #1792 proof (bfrancojr/daysong#1381); the
#                    entries are gone again (daysong#1393), so an https run
#                    now fails verification until they are restored: revert
#                    that revert, then make site-deploy in daysong
#   ios-https-build HOST [developer]
#                    as ios-build, with that redirect and
#                    webcredentials:daysong.app in the entitlements. iOS reads
#                    the domain's apple-app-site-association through Apple's
#                    CDN, which can serve a copy hours old, and a device that
#                    got a copy without the app keeps the link refused
#                    (swcd logs "sa = denied") and ends every session as a
#                    cancel. "developer" adds ?mode=developer, so the device
#                    reads the file from the domain itself; it needs Settings,
#                    Developer, Associated Domains Development turned on.
#   check LOG        check a captured app log (an iPad run's console)
#
# SERIAL=<adb serial> selects the device when several are attached. The
# phone reaches Keycloak at localhost:8080 through adb reverse.
set -euo pipefail

APP=com.trendvidia.oidcprobe
KC=bellui-oidcprobe-kc
IMAGE=quay.io/keycloak/keycloak:26.4
SDK=${ANDROID_HOME:-$HOME/Library/Android/sdk}
adb() { "$SDK/platform-tools/adb" ${SERIAL:+-s "$SERIAL"} "$@"; }
cd "$(dirname "$0")"
RUN="${TMPDIR:-/tmp}/oidcprobe-runs/$(date +%Y%m%d-%H%M%S)"

note() { printf '%s\n' "$*" >&2; }

cmd_kc_up() {
	docker rm -f $KC >/dev/null 2>&1 || true
	docker run -d --name $KC -p 8080:8080 \
		-e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin \
		-v "$PWD/realm.json:/opt/keycloak/data/import/realm.json:ro" \
		$IMAGE start-dev --import-realm >/dev/null
	local deadline=$((SECONDS + 120))
	until curl -fs http://localhost:8080/realms/bellui/.well-known/openid-configuration >/dev/null; do
		((SECONDS < deadline)) || { note "Keycloak did not come up"; docker logs $KC | tail -20 >&2; exit 1; }
		sleep 2
	done
	note "Keycloak ready; probe user id $(user_id)"
}

cmd_kc_down() { docker rm -f $KC >/dev/null; }

cmd_kc_logout() {
	curl -fs -X POST -H "Authorization: Bearer $(admin_token)" \
		"http://localhost:8080/admin/realms/bellui/users/$(user_id)/logout"
	note "ended the probe user's Keycloak sessions"
}

admin_token() {
	curl -fs -d grant_type=password -d client_id=admin-cli -d username=admin -d password=admin \
		http://localhost:8080/realms/master/protocol/openid-connect/token | sed 's/.*"access_token":"\([^"]*\)".*/\1/'
}

# user_id prints the probe user's id, the sub its tokens must carry. Read
# from Keycloak's admin API, independently of the app.
user_id() {
	curl -fs -H "Authorization: Bearer $(admin_token)" 'http://localhost:8080/admin/realms/bellui/users?username=probe&exact=true' |
		sed 's/^\[{"id":"\([^"]*\)".*/\1/'
}

build_cli() {
	CLI=$(mktemp -d)/bellui-cli
	note "building CLI (embeds the local dex) ..."
	(cd ../../cmd/bellui && go build -o "$CLI" .)
}

HTTPS_REDIRECT=https://daysong.app/oidcprobe/cb
KEYSTORE=$HOME/.android/bellui-oidcprobe.jks

cmd_android_https_build() {
	build_cli
	echo "http://localhost:8080/realms/bellui" >issuer.txt
	echo "$HTTPS_REDIRECT" >redirect.txt
	local ndk pass
	ndk=$(find "$SDK/ndk" -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
	pass=$(cat "$HOME/.android/bellui-oidcprobe.pass")
	cp manifest.pxf "${TMPDIR:-/tmp}/$$.manifest.pxf"
	trap 'cp "${TMPDIR:-/tmp}/$$.manifest.pxf" manifest.pxf; echo belluioidcprobe:/cb >redirect.txt' RETURN
	note "packaging a release APK signed with $KEYSTORE ..."
	CGO_LDFLAGS='' ANDROID_HOME="$SDK" ANDROID_NDK_HOME="$ndk" \
		"$CLI" release --target android/arm64 --android-format apk --app-id $APP --name oidcprobe \
		--keystore "$KEYSTORE" --keystore-pass "$pass" --key-name oidcprobe --key-pass "$pass"
	ls -la oidcprobe.apk
}

cmd_android_build() {
	build_cli
	echo "http://localhost:8080/realms/bellui" >issuer.txt
	local ndk
	ndk=$(find "$SDK/ndk" -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
	note "packaging arm64 APK ..."
	# CGO_LDFLAGS cleared: a host-mac's -Wl,-no_warn_duplicate_libraries is
	# fatal to the NDK's lld.
	# Packaging bumps manifest.pxf's build number; put it back after.
	cp manifest.pxf "${TMPDIR:-/tmp}/$$.manifest.pxf"
	trap 'cp "${TMPDIR:-/tmp}/$$.manifest.pxf" manifest.pxf' RETURN
	CGO_LDFLAGS='' ANDROID_HOME="$SDK" ANDROID_NDK_HOME="$ndk" \
		"$CLI" package --target android/arm64 --app-id $APP --name oidcprobe
	ls -la oidcprobe.apk
}

cmd_ios_https_build() {
	local host=${1:?usage: ios-https-build HOST [developer]} domain=webcredentials:daysong.app
	[[ ${2:-} == developer ]] && domain+="?mode=developer"
	echo "$HTTPS_REDIRECT" >redirect.txt
	mkdir -p ios
	cat >ios/Entitlements.plist <<-PLIST
		<?xml version="1.0" encoding="UTF-8"?>
		<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
		<plist version="1.0"><dict>
		<key>com.apple.developer.associated-domains</key>
		<array><string>$domain</string></array>
		</dict></plist>
	PLIST
	# Not a RETURN trap: cmd_ios_build sets its own, which would replace it.
	local rc=0
	cmd_ios_build "$host" || rc=$?
	rm -rf ios
	echo belluioidcprobe:/cb >redirect.txt
	return $rc
}

cmd_ios_build() {
	local host=${1:?usage: ios-build HOST}
	build_cli
	echo "http://$host:8080/realms/bellui" >issuer.txt
	note "packaging for iOS ..."
	# Packaging bumps manifest.pxf's build number; put it back after.
	cp manifest.pxf "${TMPDIR:-/tmp}/$$.manifest.pxf"
	trap 'cp "${TMPDIR:-/tmp}/$$.manifest.pxf" manifest.pxf' RETURN
	CGO_LDFLAGS='' "$CLI" package --target ios --app-id $APP --name oidcprobe \
		--cert "Apple Development: Benedicto Franco Jr. (D68Z8W925S)"
	echo "http://localhost:8080/realms/bellui" >issuer.txt
	ls -d oidcprobe.app
}

focus() { adb shell dumpsys window | awk '/mCurrentFocus/'; }

# waittab: until the Custom Tab has focus and has had time to load the page.
waittab() {
	local deadline=$((SECONDS + 30))
	until [[ $(focus) == *CustomTabActivity* || $(focus) == *AuthTab* ]]; do
		((SECONDS < deadline)) || { note "the Custom Tab never took focus: $(focus)"; return 1; }
		sleep 1
	done
	sleep 4
}

cmd_android_run() {
	mkdir -p "$RUN"
	note "run directory: $RUN"
	adb install -r oidcprobe.apk >/dev/null
	# shellcheck disable=SC2064
	trap "adb reverse --remove tcp:8080 >/dev/null 2>&1 || true; adb shell am force-stop $APP >/dev/null 2>&1 || true" EXIT
	adb reverse tcp:8080 tcp:8080 >/dev/null
	adb shell input keyevent KEYCODE_WAKEUP
	adb shell am force-stop $APP
	cmd_kc_logout
	adb logcat -b all -c
	adb shell monkey -p $APP -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1

	local handled=0 deadline=$((SECONDS + 240)) n mode
	while ((SECONDS < deadline)); do
		adb logcat -d -s 'Bellui:*' >"$RUN/app.log"
		grep -q 'OIDCPROBE DONE' "$RUN/app.log" && break
		n=$(grep -c 'OIDCPROBE attempt ' "$RUN/app.log" || true)
		if ((n > handled)); then
			mode=$(grep -o 'OIDCPROBE attempt [0-9]* mode=[a-z]*' "$RUN/app.log" | tail -1 | sed 's/.*mode=//')
			handled=$n
			case $mode in
			login)
				waittab
				# The form's username field has autofocus.
				[[ $(focus) == *CustomTabActivity* || $(focus) == *AuthTab* ]] || { note "focus left the tab: $(focus)"; exit 1; }
				note "attempt $n: typing on Keycloak's form"
				adb shell input text probe
				adb shell input keyevent KEYCODE_TAB
				adb shell input text probe-pass
				adb shell input keyevent KEYCODE_ENTER
				;;
			back)
				waittab
				[[ $(focus) == *CustomTabActivity* || $(focus) == *AuthTab* ]] || { note "focus left the tab: $(focus)"; exit 1; }
				note "attempt $n: pressing Back on the tab"
				adb shell input keyevent KEYCODE_BACK
				;;
			sso) note "attempt $n: no input; Keycloak should redirect on its session" ;;
			esac
		fi
		sleep 1
	done
	adb logcat -d -b events | awk '/oidcprobe|CustomTabActivity/ && /wm_(create|destroy|finish|new_intent)_activity/' >"$RUN/activities.log" || true
	check "$RUN/app.log"
}

cmd_check() {
	local log=${1:?usage: check LOG} want fail=0
	want=$(user_id)
	note "--- app"
	grep -o 'OIDCPROBE .*' "$log" | tee "${log%.log}.results" >&2
	local r="${log%.log}.results"
	pass() { note "PASS $1"; }
	failed() { note "FAIL $1"; fail=1; }
	for line in 'RESULT 1 mode=back cancelled' \
		"RESULT 2 mode=login ok sub=$want email=probe@example.com token=true" \
		"RESULT 3 mode=sso ok sub=$want email=probe@example.com token=true" \
		'DONE'; do
		if grep -qF -- "$line" "$r"; then pass "$line"; else failed "no line: $line"; fi
	done
	if grep -q LEAK "$r"; then failed "a return URL reached the app's URL handler"; else pass "no LEAK"; fi
	if ((fail == 0)); then note "ALL PASS"; else note "FAILED"; fi
	return $fail
}
check() { cmd_check "$@"; }

case "${1:-}" in
kc-up) cmd_kc_up ;;
kc-down) cmd_kc_down ;;
kc-logout) cmd_kc_logout ;;
android-build) cmd_android_build ;;
android-run) cmd_android_run ;;
ios-build) cmd_ios_build "${2:-}" ;;
android-https-build) cmd_android_https_build ;;
ios-https-build) cmd_ios_https_build "${2:-}" "${3:-}" ;;
check) cmd_check "${2:-}" ;;
*)
	note "usage: $0 {kc-up|kc-down|kc-logout|android-build|android-https-build|android-run|ios-build HOST|ios-https-build HOST|check LOG}"
	exit 2
	;;
esac
