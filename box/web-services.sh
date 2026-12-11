# The box in the browser (devboxen-web, docs/web.md): sourced by entrypoint.sh, which defines
# supervise and xvnc. web_services WEB VNC starts each service as dev on a Unix socket in WEB,
# the host directory that only the host's devbox-web reads; VNC is the screens' socket
# directory. No passwords here: nothing else can reach the sockets.
#   code    VS Code (code-server)
#   term    the terminal (ttyd, running devbox-web-attach: the box's tmux sessions)
#   api     the session API
#   screen  the browser: Google Chrome on :98 (its own profile in ~/.config/devbox-browser;
#           closed, it starts again), shown through noVNC (web-vnc.js)
#   watch   :99, Claude's screen, the same way
# DEVBOX_BROWSER=off (the box's settings, devbox-admin browser): no browser, so neither Chrome
# nor its screen :98 and bridge; about 1 GB of memory for a box whose agent drives its own
# browser on :99. Any other value, or none, is on.
web_services() { # WEB VNC
  local web="$1" vnc="$2"
  supervise web-code "$web/code.sock" code-server --auth none \
    --socket "$web/code.sock" --socket-mode 600 \
    --disable-telemetry --disable-update-check --disable-getting-started-override /home/dev
  # -W: the terminal is writable; -a: the URL names the session (?arg=NAME, checked by
  # devbox-web-attach); -O: WebSockets only from the page's own origin.
  supervise web-term "$web/term.sock" ttyd -i "$web/term.sock" -W -a -O \
    -t fontSize=14 -t disableLeaveAlert=true -t disableResizeOverlay=true \
    -t 'theme={"background":"#181818"}' \
    devbox-web-attach
  supervise web-api "$web/api.sock" node /usr/local/lib/devbox/web-api.js "$web/api.sock"
  supervise web-watch "$web/watch.sock" node /usr/local/lib/devbox/web-vnc.js "$web/watch.sock" "$vnc/99.sock"

  if [ "${DEVBOX_BROWSER:-on}" = off ]; then
    echo "devbox: DEVBOX_BROWSER=off: no browser (Chrome on :98) in devbox-web" >&2
    rm -f "$web/screen.sock" # from a start with the browser
    return 0
  fi
  xvnc 98 1600x1000
  supervise web-screen-wm "" env DISPLAY=:98 matchbox-window-manager -use_titlebar no
  # If Xvnc cannot start, Chrome otherwise exits and restarts every 2 s, leaving a 4 MB
  # BrowserMetrics file each time. Wait for a working X server, not just its socket.
  supervise web-screen-chrome "" sh -c '
    until DISPLAY=:98 xdpyinfo >/dev/null 2>&1; do sleep 2; done
    exec env DISPLAY=:98 google-chrome \
      --user-data-dir=/home/dev/.config/devbox-browser --no-first-run --no-default-browser-check \
      --password-store=basic --start-maximized
  '
  supervise web-screen "$web/screen.sock" node /usr/local/lib/devbox/web-vnc.js "$web/screen.sock" "$vnc/98.sock"
}
