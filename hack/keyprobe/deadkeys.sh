# deadkeys.sh runs ON an Android device, like keyboard.sh beside it. It plugs in
# a virtual USB keyboard, taps (X, Y) to focus one of keyprobe's fields, then
# types dead keys (#2026, #2027). Read each step's text in logcat.
#
#   adb push deadkeys.sh /data/local/tmp/
#   adb logcat -c; adb shell sh /data/local/tmp/deadkeys.sh X Y LAYOUT
#   adb logcat -d -s Bellui:I KP:I
#
# LAYOUT is what the keyboard "keyprobe-kb" is set to in Settings > Physical
# keyboard:
#   intl     English (US), International style: Shift+6 o types ô, ' e types é,
#            ` a types à, ' x types 'x, ' Backspace e types e
#   generic  none chosen, where Alt+e is the dead acute: Alt+e e types é,
#            Alt+e Space types ´, Alt+e x types ´x, Alt+e Backspace e types e
#
# With a current Gboard, run intl on the Entry (Gboard writes the keys) and on
# the Password field (it hands them back). With one that writes no hardware key
# (12.4.05, on the android-34 google_apis image), run generic on the Entry.
# Start with a fresh app: the first key is the one that used to be lost.
X=$1; Y=$2
reg='{"id":1,"command":"register","name":"keyprobe-kb","vid":6353,"pid":4660,"bus":"usb","configuration":[{"type":100,"data":[1]},{"type":101,"data":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,100]}]}'
key() { echo "{\"id\":1,\"command\":\"inject\",\"events\":[1,$1,$2,0,0,0]}"; }
tap() { key $1 1; sleep 0.08; key $1 0; sleep 0.7; }
# with MODIFIER KEY: the modifier stays down for a while after the key, as a
# hand leaves it.
with() { key $1 1; sleep 0.1; key $2 1; sleep 0.08; key $2 0; sleep 0.3; key $1 0; sleep 0.5; }
mark() { log -t KP "== $1"; }
SHIFT=42 ALT=56 A=30 E=18 O=24 X_=45 SIX=7 APOSTROPHE=40 GRAVE=41 SPACE=57 BACKSPACE=14
{
  echo "$reg"; sleep 3
  input tap $X $Y; sleep 1.5
  if [ "$3" = generic ]; then
    mark "Alt+e e"; with $ALT $E; tap $E
    mark "Alt+e Space"; with $ALT $E; tap $SPACE
    mark "Alt+e x"; with $ALT $E; tap $X_
    mark "Alt+e Backspace e"; with $ALT $E; tap $BACKSPACE; tap $E
  else
    mark "Shift+6 o"; with $SHIFT $SIX; tap $O; tap $SPACE
    mark "Shift+6 o again"; with $SHIFT $SIX; tap $O; tap $SPACE
    mark "' e"; tap $APOSTROPHE; tap $E; tap $SPACE
    mark "\` a"; tap $GRAVE; tap $A; tap $SPACE
    mark "' x"; tap $APOSTROPHE; tap $X_; tap $SPACE
    mark "' Backspace e"; tap $APOSTROPHE; tap $BACKSPACE; tap $E
  fi
  mark END
} | uinput -
