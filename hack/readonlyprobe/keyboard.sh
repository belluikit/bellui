# keyboard.sh runs ON an Android device. It plugs in a virtual USB keyboard
# through the uinput shell command (no root needed), taps (X, Y) to focus a
# field of readonlyprobe, then presses the keys a read-only field must answer
# (arrows, Shift+Left, Ctrl+C, Ctrl+A, Tab) and those it must ignore. Each step
# is logged to logcat with tag KP after it is done.
#
#   adb push keyboard.sh /data/local/tmp/
#   adb logcat -c; adb shell sh /data/local/tmp/keyboard.sh X Y
#   adb logcat -d -s Bellui:I KP:I
#
# With "tab" as a third argument it presses only Tab, Shift+Tab and Ctrl+Tab,
# tapping the field again before each, to see where the focus goes (#1928).
X=$1; Y=$2; MODE=$3
# No key or tap goes to another app.
front() { dumpsys window | grep mCurrentFocus | grep -q io.bellui.readonlyprobe || { log -t KP "ABORT: the probe is not in front"; exit 1; }; }
codes=1; i=2; while [ $i -le 58 ]; do codes=$codes,$i; i=$((i+1)); done
reg="{\"id\":1,\"command\":\"register\",\"name\":\"roprobe-kb\",\"vid\":6353,\"pid\":4660,\"bus\":\"usb\",\"configuration\":[{\"type\":100,\"data\":[1]},{\"type\":101,\"data\":[$codes,102,103,105,106,107,108,111]}]}"
key() { echo "{\"id\":1,\"command\":\"inject\",\"events\":[1,$1,$2,0,0,0]}"; }
press() { key $1 1; sleep 0.1; key $1 0; sleep 0.1; }
chord() { key $1 1; sleep 0.1; press $2; key $1 0; sleep 0.1; }
mark() { sleep 1; log -t KP "done: $1"; sleep 0.3; }
{
  echo "$reg"; sleep 3
  if [ "$MODE" = tab ]; then
    front; input tap $X $Y; sleep 1; mark "tap"
    front; press 15; mark "Tab"
    front; input tap $X $Y; sleep 1; mark "tap"
    front; chord 42 15; mark "Shift+Tab"
    front; input tap $X $Y; sleep 1; mark "tap"
    front; chord 29 15; mark "Ctrl+Tab"
    exit
  fi
  front; input tap $X $Y; sleep 1; mark "tap"
  press 106; press 106; mark "Right x2"
  chord 42 105; mark "Shift+Left"
  chord 29 46; mark "Ctrl+C"
  chord 29 30; mark "Ctrl+A"
  chord 29 46; mark "Ctrl+C after Ctrl+A"
  press 45; mark "typed x"
  press 14; mark "Backspace"
  press 111; mark "Forward-Delete"
  chord 29 47; mark "Ctrl+V"
  press 15; mark "Tab"
} | uinput -
