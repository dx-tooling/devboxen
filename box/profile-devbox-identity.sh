# devbox: the environment variables of the box's identity (docs/box.md, "A box's identity"),
# for login shells; `claude` reads them itself (claude-wrapper.sh).
if [ -r /run/devbox-identity/env ]; then
  . /run/devbox-identity/env
fi
