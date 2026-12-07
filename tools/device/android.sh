#!/bin/bash
# android.sh tries the released MyMind on an Android emulator (device.yml):
# installs the package, opens it, taps through its pages, and keeps a
# screenshot of each in device-out.
set -u
out=$PWD/device-out
mkdir -p "$out"
log() { echo "$(date +%H:%M:%S) $*" | tee -a "$out/steps.txt"; }
shot() { adb exec-out screencap -p >"$out/$1.png" && log "shot $1"; }
pkg=$(aapt dump badging apk/*.apk 2>/dev/null | sed -n "s/package: name='\([^']*\)'.*/\1/p")
adb install -r apk/*.apk >>"$out/steps.txt" 2>&1
pkg=${pkg:-$(adb shell pm list packages | grep -i mymind | head -1 | sed 's/package://' | tr -d '\r')}
log "package $pkg"
adb shell monkey -p "$pkg" -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1
sleep 25
shot 01-open
size=$(adb shell wm size | sed 's/.*: //' | tr -d '\r')
log "screen $size"
w=${size%x*}; h=${size#*x}
# The tabs at the foot: four places, left to right.
for i in 1 2 3 4; do
  adb shell input tap $((w * (2 * i - 1) / 8)) $((h - 80))
  sleep 4
  shot "02-tab-$i"
done
adb shell input keyevent KEYCODE_BACK
sleep 2
shot 03-back
adb logcat -d | grep -i -E "mymind|mygo|FATAL|AndroidRuntime" | tail -300 >"$out/logcat.txt"
log "done"
