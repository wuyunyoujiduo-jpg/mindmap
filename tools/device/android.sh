#!/bin/bash
# android.sh tries MyMind, built for x86_64 from the ref, on an Android emulator (device.yml):
# installs the package, opens it, taps through its pages, and keeps a
# screenshot of each in device-out.
set -u
# Each adb call under a limit, killed if it will not end: an emulator that
# went offline (0.116.0's, after its first picture) left one waiting for
# it half an hour, till the job's end, and nothing was kept.
ADB=$(command -v adb)
adb() { timeout -k 5 90 "$ADB" "$@"; }
out=$PWD/device-out
mkdir -p "$out"
log() { echo "$(date +%H:%M:%S) $*" | tee -a "$out/steps.txt"; }
shot() { adb exec-out screencap -p >"$out/$1.png" && log "shot $1"; }
pkg=$(aapt dump badging apk/*.apk 2>/dev/null | sed -n "s/package: name='\([^']*\)'.*/\1/p")
adb install -r apk/*.apk 2>&1 | tee -a "$out/steps.txt"
pkg=${pkg:-com.wuyunyoujiduo.mindmap}
log "package $pkg"
# The log as it is written, from the start: an emulator that goes offline
# takes what it kept with it (0.116.0's, twice, as the app opened).
"$ADB" logcat -c 2>/dev/null
("$ADB" logcat -v time >"$out/live.txt" 2>&1 &)
(while [ ! -e "$out/.end" ] && sleep 5; do echo "$(date +%H:%M:%S) $(timeout 5 "$ADB" get-state 2>&1) $(cat /proc/loadavg) $(free -m | awk '/Mem/{print "free",$7"M"}')"; done >"$out/pulse.txt" 2>&1 &)
adb shell monkey -p "$pkg" -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1
sleep 25
shot 01-open
[ "$(adb get-state 2>/dev/null)" = device ] || log "the emulator is gone: $(adb devices 2>&1 | tr '\n' ' ')"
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
# The icon held lists 记一条, 说一条 and 今天 (0.115): what Android keeps of
# them, and the addresses they open, opened as they would be.
adb shell dumpsys shortcut 2>/dev/null | grep -A40 "Package: $pkg" | grep -E "id=|shortLabel" | head -20 | tee -a "$out/steps.txt"
adb shell monkey -p "$pkg" -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1
sleep 4
for to in note today; do
  adb shell am start -a android.intent.action.VIEW -d "mymind://$to" "$pkg" >>"$out/steps.txt" 2>&1
  sleep 5
  shot "04-shortcut-$to"
  adb shell input keyevent KEYCODE_BACK
  sleep 2
done
# The widget on the home screen (internal/homewidget): its provider known
# to the system, and what the app last gave it.
log "widget"
timeout -k 5 60 "$ADB" shell dumpsys appwidget 2>/dev/null | grep -i -B2 -A6 "TodayWidget" | head -40 | tee -a "$out/steps.txt"
timeout -k 5 30 "$ADB" shell run-as "$pkg" cat shared_prefs/mymind_home_widget.xml 2>&1 | head -20 | tee -a "$out/steps.txt"
adb logcat -d | grep -i -E "mymind|mygo|FATAL|AndroidRuntime|DEBUG|libc|panic|goroutine" | tail -400 >"$out/logcat.txt"
# A crash whole, from its head (0.115.0's was cut to its tail), the app's
# own lines, and what the system kept of a freeze (ANR).
# Each under a minute's limit: adb root hung the run once (0.115.0).
timeout -k 5 60 "$ADB" logcat -d -b crash >"$out/crash.txt" 2>&1
timeout -k 5 60 "$ADB" logcat -d >"$out/all.txt" 2>&1
grep -B5 -A120 -E "FATAL EXCEPTION|panic:|fatal error:|ANR in" "$out/all.txt" | head -1500 >"$out/fatal.txt"
rm -f "$out/all.txt"
timeout -k 5 60 "$ADB" shell 'ls /data/anr; for f in /data/anr/*; do echo "== $f"; head -400 "$f"; done' >"$out/anr.txt" 2>&1
log "done"
touch "$out/.end"
pkill -f "logcat -v time" 2>/dev/null
grep -i -E "mymind|mygo|homewidget|TodayWidget|FATAL|AndroidRuntime|lowmemory|lmkd|kill" "$out/live.txt" | tail -300 >"$out/live-app.txt"
tail -200 "$out/live.txt" >"$out/live-end.txt"
rm -f "$out/live.txt" "$out/.end"

# What was kept, into the log as well: the artifacts' downloads are out of
# some readers' reach, the log is not. Pictures made smaller first.
for f in "$out"/*.png; do convert "$f" -resize 540x "$f" 2>/dev/null; done
echo "=====DEVICE-OUT-BEGIN====="
tar czf - -C "$out" . | base64
echo "=====DEVICE-OUT-END====="
