#!/bin/sh
# Starts the real app for an agent to drive with mygo-automation (MyGo's
# plugins/automation): built with -tags e2e, on a fresh home of its own,
# under Xvfb where there is no screen (Linux needs GTK 4.14: apt-get
# install libgtk-4-1 xvfb fonts-noto-cjk). Then:
#
#   tools/drive.sh                   # starts it; prints the socket
#   export MYGO_AUTOMATION=<socket>
#   mygo-automation open && mygo-automation snapshot -i
#   mygo-automation press key=ink:下一步 --settle
#   mygo-automation screenshot /tmp/app.png
#
# The views are made anew at each redraw (bridge.go), so a ref (@e7)
# goes stale at once: act by key= (ink:, accent:, ghost:, soft: and the
# text) or on the refs a --settle diff has just given.
set -eu
cd "$(dirname "$0")/.."
dir=${DRIVE_DIR:-$(mktemp -d)}
mkdir -p "$dir/home"
go build -tags e2e -o "$dir/mindmap" .
go build -o "$dir/mygo-automation" github.com/egoist/mygo/plugins/automation/cmd/mygo-automation
sock="$dir/app.sock"
rm -f "$sock"
run=""
if [ "$(uname)" = Linux ] && [ -z "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]; then
	run="xvfb-run -a -s '-screen 0 1440x900x24'"
fi
HOME="$dir/home" MYGO_AUTOMATION="$sock" nohup sh -c "$run \"$dir/mindmap\"" >"$dir/app.log" 2>&1 &
i=0
while [ ! -S "$sock" ] && [ $i -lt 60 ]; do sleep 0.5; i=$((i + 1)); done
[ -S "$sock" ] || { echo "没有起来，看 $dir/app.log" >&2; exit 1; }
echo "MYGO_AUTOMATION=$sock"
echo "mygo-automation: $dir/mygo-automation"
echo "日志: $dir/app.log"
