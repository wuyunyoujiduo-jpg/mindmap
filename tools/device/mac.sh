#!/bin/bash
# mac.sh tries the released MyMind on a Mac as a person would (device.yml):
# it installs the disk image, opens the app, presses the system-wide
# shortcuts from another app, copies, looks at the menu bar, and keeps a
# screenshot and a line of what it found at each step, in device-out.
set -u
out=$PWD/device-out
mkdir -p "$out"
# lim runs a command for at most n seconds: a script of System Events
# waits for ever on a permission no one answers on a runner (the first
# run hung there an hour).
lim() { n=$1; shift; perl -e 'alarm shift; exec @ARGV' "$n" "$@"; }
log() { echo "$(date +%H:%M:%S) $*" | tee -a "$out/steps.txt"; }
shot() { lim 20 screencapture -x "$out/$1.png" 2>>"$out/steps.txt" && log "shot $1" || log "shot $1 FAILED"; }
keys() { lim 20 osascript -e "tell application \"System Events\" to $1" 2>>"$out/steps.txt" || log "keys FAILED: $1"; }
front() { lim 20 osascript -e "tell application \"$1\" to activate" 2>>"$out/steps.txt"; sleep 1; }

v=${VERSION:-$(gh release view --json tagName -q .tagName | sed 's/^v//')}
log "version $v on $(sw_vers -productVersion) $(uname -m)"
gh release download "v$v" -p "mymind-$v-arm64.dmg" -D dmg || { log "no disk image"; exit 1; }
mnt=$(hdiutil attach -nobrowse dmg/*.dmg | awk -F'\t' '/\/Volumes\//{print $NF}')
cp -R "$mnt/MyMind.app" /Applications/ && hdiutil detach -quiet "$mnt"
xattr -dr com.apple.quarantine /Applications/MyMind.app
log "installed $(defaults read /Applications/MyMind.app/Contents/Info CFBundleShortVersionString)"

conf="$HOME/Library/Application Support/MindMap"
shot 00-desktop
open /Applications/MyMind.app
sleep 20
shot 01-first-open
pgrep -lf MyMind >>"$out/steps.txt" || log "NOT RUNNING after open"

# The system-wide shortcuts, pressed while another app is in front.
front Finder
keys 'key code 49 using {control down, option down}' # ⌃⌥Space: quick capture
sleep 3
shot 02-quick-capture
keys 'keystroke "设备检查：快速记录的一行"'
keys 'key code 36' # Return: 记下
sleep 3
shot 03-after-capture

front Finder
printf '设备检查：剪贴板里的一段话' | pbcopy
keys 'key code 9 using {control down, option down}' # ⌃⌥V: keep the clipboard
sleep 4
shot 04-clipboard-kept

# What the app wrote: the maps folder, 收集's files, its log.
ls -la "$HOME/Documents/MyMind" >"$out/maps-folder.txt" 2>&1
find "$HOME/Documents/MyMind/.library" -newer "$out/00-desktop.png" -type f 2>/dev/null | head -50 >"$out/library-new.txt"
grep -rl "设备检查" "$HOME/Documents/MyMind" 2>/dev/null >"$out/found-texts.txt"
log "files holding what was written: $(wc -l <"$out/found-texts.txt")"

# The menu bar's icon and its menu.
front MyMind
shot 05-app-front
keys 'tell process "MyMind" to get name of every menu bar item of menu bar 2' >"$out/tray.txt" 2>&1
lim 20 osascript -e 'tell application "System Events" to tell process "MyMind" to get name of every menu bar item of menu bar 2' >>"$out/tray.txt" 2>&1
lim 20 osascript -e 'tell application "System Events" to tell process "MyMind" to click menu bar item 1 of menu bar 2' >>"$out/tray.txt" 2>&1
sleep 2
shot 06-tray-menu
keys 'key code 53'

# Login item and notifications as the system holds them.
lim 20 osascript -e 'tell application "System Events" to get the name of every login item' >"$out/login-items.txt" 2>&1
lim 30 sfltool dumpbtm 2>/dev/null | grep -i -A6 mymind >>"$out/login-items.txt"

cp "$conf/mymind.log" "$out/" 2>/dev/null
cp "$conf/screenshot.log" "$out/" 2>/dev/null
cp "$conf/config.json" "$out/" 2>/dev/null
log "done"

# What was kept, into the log as well: the artifacts' downloads are out of
# some readers' reach, the log is not. Pictures made smaller first.
for f in "$out"/*.png; do sips -Z 1400 "$f" >/dev/null 2>&1; done
echo "=====DEVICE-OUT-BEGIN====="
tar czf - -C "$out" . | base64 -b 76
echo "=====DEVICE-OUT-END====="
