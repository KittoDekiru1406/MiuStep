#!/usr/bin/env bash
# All synthetic input is confined to a fresh virtual display.
set -euo pipefail
bin=${1:-/usr/bin/miustep}
work=$(mktemp -d)
export HOME=$work XDG_CONFIG_HOME=$work XDG_SESSION_TYPE=x11
unset WAYLAND_DISPLAY DISPLAY XAUTHORITY
Xvfb -displayfd 3 -screen 0 1024x768x24 -nolisten tcp 3>"$work/display" &
server=$!
trap 'kill "$server" 2>/dev/null || true; rm -rf "$work"' EXIT
for _ in {1..50}; do [[ -s $work/display ]] && break; sleep .1; done
read -r number < "$work/display"
[[ $number =~ ^[0-9]+$ ]]
export DISPLAY=:$number
kill -0 "$server"
xcompmgr -a &
xev -geometry 800x600+0+0 -event mouse >"$work/events" &
sleep .5
"$bin" -no-open -duration 16s > "$work/url" &
pid=$!
sleep .6
read -r u <"$work/url"
port=${u##*:}
port=${port%%/*}
call(){
 body=${2:-}
 exec 3<>/dev/tcp/127.0.0.1/$port
 printf 'POST /%s HTTP/1.1\r\nHost: 127.0.0.1:%s\r\nOrigin: %s\r\nX-Miu: %s\r\nConnection: close\r\nContent-Length: %s\r\n\r\n%s' "$1" "$port" "${u%/*}" "${u##*#}" "${#body}" "$body" >&3
 tail -1 <&3
 exec 3>&-
}
call state | grep -q '"key":true'
call replace | grep -q '"replace":true'
sleep .5
xdotool mousemove 620 431
sleep .2
xwininfo -root -tree | grep 'MiuStep marker.*13x13+614+425'
call save '{"Marker":"paw","Pet":"golden"}' | grep -q '"Marker":"paw"'
sleep .25
xwininfo -root -tree | grep 'MiuStep marker.*25x25+608+419'
xdotool click 1 mousedown 1 mousemove 625 432 mouseup 1 click 4
sleep .3
grep -q 'root:(620,431)' "$work/events"
grep -q 'root:(625,432)' "$work/events"
grep -q 'button 4' "$work/events"
call state | grep -q '"replace":true'
if [[ ${MIU_TEST_FILES:-0} == 1 ]]; then
  GDK_BACKEND=x11 python3 "$(dirname "$0")/file_drag.py" "$work" &
  fixture=$!
  for _ in {1..30}; do [[ -f $work/ready ]] && break; sleep .1; done
  test -f "$work/ready"
  xdotool mousemove 120 200 sleep .1 mousedown 1 sleep .12
  for x in {140..660..20}; do xdotool mousemove "$x" 200; sleep .025; done
  xdotool sleep .2 mouseup 1
  wait "$fixture"
  cmp "$work/miu sample.txt" "$work/received.txt"
  call state | grep -q '"replace":true'
  echo "File drag with replacement active passed"
fi
xdotool key ctrl+alt+m
sleep .3
call state | grep -q '"paused":true.*"replace":false'
xdotool key ctrl+alt+m
sleep .3
call replace | grep -q '"replace":true'
sleep .4
kill -STOP "$pid"
sleep .6
kill -CONT "$pid"
sleep .3
call state | grep -q '"replace":false'
call quit >/dev/null
wait "$pid"
echo "X11 marker, events, pause and stall checks passed"
