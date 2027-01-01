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
compositor=$!
xev -geometry 800x600+0+0 -event mouse >"$work/events" &
sleep .5
# A working DISPLAY (as with XWayland) must not bypass the session guard.
# These are environment checks, not native KDE or GNOME sessions.
for desktop in KDE GNOME; do
  for signal in session socket; do
    session=x11
    socket=""
    if [[ $signal == session ]]; then session=wayland; else socket=wayland-0; fi
    if XDG_CURRENT_DESKTOP="$desktop" XDG_SESSION_TYPE="$session" WAYLAND_DISPLAY="$socket" \
        "$bin" -duration 1s > /dev/null 2>"$work/refusal"; then
      echo "Unexpected X11 overlay on $desktop Wayland ($signal)" >&2
      exit 1
    fi
    grep -q 'does not support Wayland' "$work/refusal"
  done
  echo "$desktop Wayland session and socket guards passed"
done
cc "$(dirname "$0")/x11_input.c" -o "$work/probe" -lX11 -lXi -lXfixes -lXrender -lXext
mkfifo "$work/buttons" "$work/replies"
"$work/probe" <"$work/buttons" >"$work/replies" &
probe=$!
exec 4>"$work/buttons" 5<"$work/replies"
read -rt 3 reply <&5
[[ $reply == ready ]]
for button in {1..7}; do
  xdotool click --delay 0 "$button"
  printf '\n' >&4
  read -rt 3 reply <&5
  [[ $reply == ok ]]
done
exec 4>&- 5<&-
wait "$probe"
echo "X11 between-frame button and scroll checks passed"
start_app(){
  "$bin" -no-open -duration 40s > "$work/url" &
  pid=$!
  sleep .6
  read -r u <"$work/url"
  port=${u##*:}
  port=${port%%/*}
}
# The helper owns the XFixes hide request. Check the process itself,
# including while the parent is frozen and cannot update its HTTP state.
find_guard(){
  for child in /proc/"$pid"/task/*/children; do
    for candidate in $(cat "$child" 2>/dev/null); do
      if grep -aq -- '-cursor-guard' "/proc/$candidate/cmdline" 2>/dev/null; then
        guard=$candidate
        return 0
      fi
    done
  done
  echo "Missing cursor guard" >&2
  return 1
}
guard_exited(){
  for _ in {1..20}; do
    if ! [[ -d /proc/$guard ]] || grep -q '^State:.*Z' "/proc/$guard/status" 2>/dev/null; then
      return 0
    fi
    sleep .025
  done
  echo "Cursor guard still alive" >&2
  return 1
}
start_app
call(){
 body=${2:-}
 exec 3<>/dev/tcp/127.0.0.1/$port
 printf 'POST /%s HTTP/1.1\r\nHost: 127.0.0.1:%s\r\nOrigin: %s\r\nX-Miu: %s\r\nConnection: close\r\nContent-Length: %s\r\n\r\n%s' "$1" "$port" "${u%/*}" "${u##*#}" "${#body}" "$body" >&3
 tail -1 <&3
 exec 3>&-
}
call state | grep -q '"key":true'
# Let the pet warm up its 4 Hz sleep loop. The first motion must move
# the panel without waiting for the next quarter-second animation frame.
xdotool mousemove 200 320
sleep 11.5
xdotool mousemove 760 320
sleep .14
xwininfo -root -tree | grep -E '"MiuStep".*[0-9]+x[0-9]+\+[67][0-9]{2}\+'
echo "X11 wake on movement passed"
call replace | grep -q '"replace":true'
sleep .5
find_guard
call 'focus?minutes=15' | grep -q '"paused":true.*"replace":false'
guard_exited
call resume | grep -q '"paused":false.*"replace":false'
sleep .2
call replace | grep -q '"replace":true'
sleep .5
find_guard
call restore | grep -q '"replace":false'
guard_exited
call restore | grep -q '"replace":false'
sleep .15
call state | grep -q '"paused":false.*"replace":false'
call replace | grep -q '"replace":true'
sleep .5
find_guard
echo "Repeated restore left the pointer enabled and pet visible"
xdotool mousemove 620 431
sleep .2
xwininfo -root -tree | grep 'MiuStep marker.*13x13+614+425'
call save '{"Marker":"paw","Pet":"golden"}' | grep -q '"Marker":"paw"'
sleep .25
xwininfo -root -tree | grep 'MiuStep marker.*25x25+608+419'
call save '{"LargeMarker":true}' | grep -q '"LargeMarker":true'
sleep .15
xwininfo -root -tree | grep 'MiuStep marker.*37x37+602+413'
call save '{"LargeMarker":false}' | grep -q '"LargeMarker":false'
sleep .15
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
  GDK_BACKEND=x11 python3 "$(dirname "$0")/selection.py" "$work" &
  fixture=$!
  for _ in {1..30}; do [[ -f $work/selection-ready ]] && break; sleep .1; done
  test -f "$work/selection-ready"
  xdotool mousemove 1 200 sleep .1 mousedown 1 sleep .1 mousemove 388 200 sleep .1 mouseup 1
  for _ in {1..20}; do [[ -f $work/selected ]] && break; sleep .1; done
  test -f "$work/selected"
  xdotool mousemove 403 200 sleep .1 mousedown 1 sleep .1 mousemove 560 200 sleep .1 mouseup 1
  wait "$fixture"
  test -f "$work/resized"
  call state | grep -q '"replace":true'
  echo "Text selection and pane resize with replacement active passed"
fi
xdotool key ctrl+alt+m
sleep .3
guard_exited
call state | grep -q '"paused":true.*"replace":false'
xdotool key ctrl+alt+m
sleep .3
call replace | grep -q '"replace":true'
sleep .4
find_guard
kill -STOP "$pid"
sleep .6
guard_exited || { kill -CONT "$pid"; exit 1; }
kill -CONT "$pid"
sleep .3
call state | grep -q '"replace":false'
call quit >/dev/null
wait "$pid"
echo "X11 marker, events, pause and stall checks passed"
start_app
call state | grep -q '"replace":false'
call replace | grep -q '"replace":true'
sleep .5
find_guard
kill -KILL "$pid"
wait "$pid" || [[ $? == 137 ]]
guard_exited
start_app
call state | grep -q '"replace":false'
call replace | grep -q '"replace":true'
sleep .5
find_guard
kill "$compositor"
wait "$compositor" || true
wait "$pid"
guard_exited
if xwininfo -root -tree | grep 'MiuStep marker'; then exit 1; fi
echo "X11 guard exited after crash and loss of compositor"
