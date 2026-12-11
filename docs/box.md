# Boxes

A box is a long-lived container to develop in: for projects that are built as a Docker stack
even in development, and for Claude Code working on them. Each box runs **its own Docker
daemon**, so `docker compose up` inside it works as on any workstation, at native speed (it
is a container, not a VM), while staying isolated from the host, from whatever else runs on
it, and from the other boxes ([security.md](security.md)). On a host with hardware
virtualization, each box runs in a **virtual machine** of its own by default, with its own
kernel: [vm.md](vm.md).

Every box comes with Docker, git, `gh`, Node.js, Google Chrome, Claude Code, Codex CLI and
[mise](https://mise.jdx.dev) (for a project's tools and tasks from its `mise.toml`). Codex is
installed with OpenAI's standalone installer (`~/.local/bin/codex`; run
`curl -fsSL https://chatgpt.com/codex/install.sh | sh` again to update it) and logs in per box:
`codex login --device-auth` prints a link and a code to enter in your browser. mise is
installed with its own installer into `~/.local/bin` and updates itself (`mise self-update`);
interactive shells activate it (`~/.bashrc`), and its shims are on PATH for everything else
(Claude's commands, VS Code, scripts).

A host can have **several boxes** (e.g. one per client or project), created, listed,
entered and destroyed from your laptop. A box is the compose project `devbox-<name>` from
[`box/docker-compose.yaml`](../box/docker-compose.yaml): boxes are runtime state, not
configuration.

## Hosts

devboxen runs boxes on one or more hosts, each an Ubuntu 24.04 machine (x86_64) you reach
over SSH as root:

- **A VPS** that is always on: boxes are there whenever you are.
- **An on-demand cloud host** ([`tofu/aws-host`](../tofu/aws-host/), [aws.md](aws.md)): an EC2 instance that
  runs only while you use it. A stopped instance costs only its disks and IP; the CLI starts
  it when you connect, and a schedule stops it every night in any case. Everything the boxes
  keep lives on a separate EBS data volume (snapshotted daily, see
  [`ansible/data-volume.yml`](../ansible/data-volume.yml)). Stopping it ends every session
  there, like a reboot.

All hosts get the same plays and run the same image; boxes, sessions and the Claude token
are per host.

## Using it

On your computer, the `devboxen` command (needs `ssh`; settings: [config.md](config.md)):

```bash
devboxen shell                       # into the default box (main), login shell, session "shell"
devboxen shell client2               # into the box "client2"
devboxen shell client2 work          # box "client2", another independent session "work"
devboxen claude                      # Claude Code in the default box (session "claude")
devboxen claude client2 api          # a second Claude in "client2" (session "claude-api")
devboxen pull myproject/out          # a file or folder from the default box to ~/Downloads
devboxen pull client2:work/a.zip .   # from the box "client2", into the current folder
devboxen pull main:a.txt main:b/ --to ~/Desktop   # several at once
devboxen push report.pdf photos/     # to the box's /home/dev (--to [box:]dir: elsewhere)
devboxen list                        # boxes of all hosts: status, memory, CPUs, sessions (* = attached)
devboxen ports main                  # TCP listeners inside the box, including localhost ports
devboxen tunnel main 32795           # forward to localhost:32795; Ctrl-C to stop

devboxen create client2              # a new box (options: --mem 4g --cpus 4; a VM box: --disk 100g)
devboxen create tools --container    # a container box on a host whose boxes are VMs by default
devboxen stop client2                # stop it (frees its memory; everything stays)
devboxen start client2
devboxen destroy client2             # type the name to confirm; deletes its data

devboxen login                       # one Claude Code login for all boxes of a host
devboxen github push                 # the GitHub tokens to all boxes

# Another host: append @<host> to a box
devboxen shell @cloud                # into its default box; starts an on-demand host if it is stopped
devboxen claude main@cloud api       # box main there, session claude-api
devboxen create client2@cloud --mem 12g --cpus 4
devboxen host status                 # running / stopped, instance type, IP
devboxen host start | stop           # stop: lists the boxes and sessions, asks
devboxen costs                       # what an on-demand host costs

devboxen tui                         # all of the above as a menu
```

`devboxen tui` shows every host's boxes and sessions (and an on-demand host's costs) and
lets you pick what to do: reattach a session, start a new shell or Claude Code session,
create, start, stop or destroy a box, start or stop a host. It prints the command it runs,
so you learn the shortcut, and comes back when the command ends (for a session: when you
detach with Ctrl-b d or exit). Esc goes back. `NO_COLOR=1` turns colours off.

Box names: 1–11 characters, lowercase letters, digits and `-` (the box's bridge `dbx-<name>`
must fit Linux's 15-character interface names). The **default box** is `main` if it exists,
else the only box.

`devboxen shell` and `devboxen claude` run `ssh -o ForwardAgent=no -t root@<host> devbox -b
<box> -s <session>`: no agent goes along, whatever `~/.ssh/config` says.

**GitHub, for all boxes: fine-grained tokens, one per owner.** A box holds no SSH key and
needs no connection from your laptop: `git` and `gh` go over HTTPS with GitHub fine-grained
personal access tokens. Such a token belongs to one resource owner (a user or an org), so
there is one per owner, kept encrypted (age) in your instance repository (plaintext:
`owner=token` lines, the first the default). `devboxen github push` decrypts them on your
laptop and sends them to `devbox-admin github set` on every running host, which stores them
as `/var/lib/devbox/shared/github-tokens` (mode 0400, UID 1000), mounted read-only into every
box; read at every use, so a new set needs no restart. In a box:

- **git** asks [`git-credential-github`](../box/git-credential-github.sh) (in `/etc/gitconfig`, with
  `useHttpPath`): the token of the repository's owner, `x-access-token` as the user name. A
  repository of an owner without a token gets no credentials (public ones still clone).
- **SSH remotes** (`git@github.com:…`, `ssh://git@github.com/…`, in existing checkouts too)
  are rewritten to HTTPS (`url.https://github.com/.insteadOf`), so nothing needs changing.
- **gh** is a wrapper ([`gh-wrapper.sh`](../box/gh-wrapper.sh)) that sets `GH_TOKEN` for each call:
  the owner from `-R`/`--repo` or `GH_REPO`, else from an argument naming a repository
  (`OWNER/REPO`, a github.com URL, `repos/OWNER/…` in `gh api`), else from the current
  directory's repository, else the default token. With `GH_TOKEN` already set, gh runs as it
  is. Claude Code uses the same `git` and `gh`.

A new token, or one for another owner: create it on GitHub (Settings → Developer settings →
Fine-grained tokens; resource owner = that user or org; repositories and permissions as
narrow as the work allows, e.g. Contents, Pull requests, Issues, Workflows: read and write),
then add it to the encrypted token file (`devboxen github edit`) and `devboxen github push`.
Commits need an identity in the box: `git config --global user.name/user.email`.

**A box's identity: a box that works as one person or agent.** By default a box works as
whoever owns the shared GitHub tokens, and commits under whatever `git config` says. A box
that stands for one GitHub account (an agent with an account of its own, a colleague's box)
gets an identity instead: its own GitHub tokens, git name and address, and environment
variables. The lines come on stdin, so they can be piped from wherever they are kept:

```bash
sops decrypt team/brian.identity | devboxen identity set brian@vs5
devboxen identity status brian@vs5        # what it holds, without secret values
devboxen identity clear brian@vs5
```

```
# one key and value per line
github luminor-project=github_pat_…        # as `github push`'s lines, the first the default
git-name Brian
git-email brian@example.com
env TEAM_MEMBER=brian                      # letters, digits and . _ : / @ + - in values
```

`devbox-admin identity <box> set` keeps it in `/var/lib/devbox/identity/<box>/` (owned by
UID 1000, mode 0400), mounted read-only at `/run/devbox-identity`, so a new identity needs no
restart. A box with GitHub tokens of its own uses only those: git and gh never fall back to
the shared ones. git includes its `gitconfig` (from `/etc/gitconfig`); login shells
(`/etc/profile.d/devbox-identity.sh`) and `claude` (its wrapper) read its `env`. A VM box
gets a copy in its VM, as with the shared tokens. Destroying the box removes its identity. The
setting is per box; the shared tokens and the Claude Code login stay per host.

**Claude Code login, once for all boxes:** `devboxen login` runs `claude setup-token`
(on your laptop if Claude Code is installed there, else in a box), which prints a long-lived
token after you log in in the browser; paste it and it is stored root-only on the host
(`/var/lib/devbox/shared/claude-oauth-token`, mode 0400, UID 1000), mounted read-only into
every box. (A box whose env file `/var/lib/devbox/boxes/<name>.env` sets `DEVBOX_SHARED_DIR`
gets that host directory there instead, e.g. one with only the Claude token and no GitHub
tokens; devbox-admin does not maintain such a directory.) Each box's `claude` is a small wrapper ([`claude-wrapper.sh`](../box/claude-wrapper.sh))
that exports it as `CLAUDE_CODE_OAUTH_TOKEN` and starts the real Claude Code; it is read at
every start, so a new token (or `devbox-admin token clear`) needs no restart. Only the login
is shared: settings, MCP servers, history and project memory stay **per box** (Claude keys
project data by path, so the same checkout path in two boxes must not share it). Without a
token, each box logs in on its own (`claude` prints a URL). Login shells would find the real
`claude` first (Ubuntu's `~/.profile` puts `~/.local/bin` in front of PATH), so the box's
entrypoint appends a line to `~/.profile` that puts the wrapper back in front. A box's first
`claude` start still asks for a theme and to trust the folder, but not for a login.

**Sessions survive sleep and lost connections.** Every interactive session runs in **tmux
inside the box**, named after its command (`shell`, `claude`, …) or as you name it. When the
laptop sleeps or the network goes, the session (and Claude, mid-task) keeps running on the
host. The CLI notices the dead connection within ~45 s (SSH keepalives) and
**reconnects by itself** until you press Ctrl-C; running the same task again later also
reattaches. A second terminal connection to the **same** session takes it over (the old terminal is
detached; that is what lets a reconnect reclaim a session from a dead connection). For
**another** session side by side, give it a name. The task ends when you leave: `exit`, or
detach with **Ctrl-b d** (the session keeps running). tmux's status line names host, box and
session, e.g. `[cloud:main:shell]`, so sessions on different hosts don't get mixed up. The
browser UI attaches the same sessions, without detaching anyone.

| | |
|---|---|
| Reattach | the same command again: `devboxen shell [box] [name]`, `devboxen claude [box] [name]` |
| More windows in a session | Ctrl-b c (new), Ctrl-b n / p (next / previous) |
| List boxes and sessions | `devboxen list` |
| Scroll back | mouse wheel, or Ctrl-b [ (q to leave) |

Sessions do **not** survive a rebuild or restart of the box itself.

**On a host**, [`devbox`](../host/bin/devbox) enters a box and
[`devbox-admin`](../host/bin/devbox-admin) manages them (both installed to `/usr/local/bin`
by [`ansible/host.yml`](../ansible/host.yml)); the CLI calls them over SSH:

```bash
devbox [-b BOX] [-s SESSION] [command]       # e.g. devbox -b client2 -s work, devbox claude
devbox-admin create NAME [--vm | --container] [--mem 8g] [--cpus 6] [--disk 100g]
devbox-admin list | stop NAME | start NAME | rebuild [NAME…]
devbox-admin destroy NAME --confirm NAME
devbox-admin browser NAME [on | off]
devbox-admin token set < token | token status | token clear
devbox-admin github set < owner=token lines | github status | github clear
```

`devbox` runs the command in the box's tmux session of that name on a terminal (attach or
create), without one (scripts) directly. It takes no SSH agent along. The files a box reads
from the host are owned by UID 1000 (`dev` inside, through Sysbox's ID-mapped mount; on the
host, UID 1000 is the shell-less `sysbox` account the Sysbox installer added).

`devbox-admin` keeps each box's settings in `/var/lib/devbox/boxes/<name>.env`
(`DEVBOX_NAME`, `DEVBOX_MEM`, `DEVBOX_CPUS`, `DEVBOX_BROWSER=off` for a box without its own
browser; for a VM box also `DEVBOX_KIND=vm`,
`DEVBOX_DISK`, `DEVBOX_VM_CID`) and runs [`box/docker-compose.yaml`](../box/docker-compose.yaml)
from the install in `/opt/devboxen` with it. The image is `DEVBOXEN_BOX_IMAGE` from
`/etc/devboxen/host.env` (a published one, pulled), or `devboxen-box:local`, built on the
host from `box/`.

**Dev servers** inside a box (e.g. a compose stack publishing `32795`): use
`devboxen tui` → **Ports** to list TCP listeners, their process or Docker container
names, and choose one to forward, or run
`devboxen ports main` and `devboxen tunnel main 32795` directly. For a container's port,
the list shows the container's own port behind it (`container: app_nginx → 80 (HTTP)`):
a published `80` speaks plain HTTP (`http://localhost:…`; `https://` there fails with
`SSL_ERROR_RX_RECORD_TOO_LONG`), a published `443` HTTPS if the app serves it. The local listener is
bound to `127.0.0.1` only; `--local-port 4000` changes its port if `32795` is occupied.
Use the same port when the app redirects to an absolute `localhost` URL with its own port.
For an IPv6-only listener, the TUI selects `::1` automatically; from the CLI, pass
`--remote-addr ::1`.
The tunnel reaches the listener inside the box, including one bound only to its loopback
address. It passes TCP bytes unchanged, so `https://localhost:32795` works with TLS,
HTTP/2 and WebSockets. Keep the tunnel command running while browsing; Ctrl-C closes it.

For a certificate made with mkcert **inside the box**, your laptop's browser also needs
to trust that box's mkcert root CA. The tunnel does not change or bypass certificate checks.
You can copy the public CA certificate with
`devboxen pull main:.local/share/mkcert/rootCA.pem ~/Downloads` and import that PEM into your
computer's trusted roots. Never copy or trust `rootCA-key.pem`. If you prefer, use the
box's own browser in devboxen-web; it already trusts the box's mkcert CA.

### Transferring files with the menu

`devboxen tui`, "Files: download and upload": pick the box, then two panes appear, this
computer on the left and the box (from `/home/dev`) on the right, as in Midnight Commander.
Looking changes nothing; a folder of the box is read when you open it.

| Key | |
|---|---|
| Tab | the other side becomes the active one |
| arrows, j/k, PgUp/PgDn | move; → or Enter opens a folder, ← goes up |
| Space | mark a file or folder (marks stay while you walk); `a` marks all in the folder |
| `.` · `~` · `/` | show dot files · home · type a path to jump to |
| `n` | a new folder (on the active side, e.g. as the target of an upload) |
| `c` or F5 | copy the marked ones (or the one under the cursor) into the folder the other pane shows: a download from the box side, an upload from the computer side. It lists what happens, warns about files that exist there already, and runs `devboxen pull` or `push` (shown, so you have the command for next time) |
| `q` | back to the menu |

Links are followed, so what arrives is the content. Existing destination names require
confirmation (on the command line: `--force`); files may be overwritten and folders merged.
Sources with the same destination name must be copied separately.

### Scripts

`devboxen exec box[@host] [--] command [arg…]` runs one command in a box as `dev`, for scripts
on your computer that work in a box: no terminal and no tmux session; stdin and stdout are passed
through, and the command's exit status becomes `devboxen`'s. The command runs directly, not in a
login shell. Wrap it in `bash -lc '…'` for one, which also brings the box's identity into its
environment (`/etc/profile.d`). A script can start something that keeps running, which someone
attaches to later with `devboxen shell box@host NAME`, by making the tmux session itself:

    devboxen exec brian@vs5 -- bash -lc 'tmux new-session -d -s work "make watch"'

## In the browser

Every box can also be used from a browser, anywhere (password-protected): the boxes of all
hosts; a box opens as VS Code (code-server, on `/home/dev`), the box's own Chrome or Claude's
screen (tabs, below), beside a terminal that attaches the box's tmux sessions, the same ones
`devboxen shell` attaches. How, and its security: [web.md](web.md).

In the box: code-server, ttyd, a small session API and the screens' bridges (see "A browser
of your own" below) run as `dev`, started and restarted by the entrypoint, on Unix sockets in
`/run/devbox-web` (the host directory
`/var/lib/devbox/web/boxes/<box>`, created by devbox-admin); logs in
`/var/log/devbox-web-*.log`. No network port. VS Code costs a few hundred MB of the box's
memory while a window is open.

## A browser for Claude and for e2e tests

Every box has **Google Chrome** (stable, from Google's apt repo; Ubuntu's Chromium is a
snap, which does not run in containers) and a **virtual screen** `:99` (1920×1080; TigerVNC's
Xvnc, an X server that can also be watched), started and kept running by the entrypoint;
`DISPLAY=:99` is set for every process. You can watch it, and take it over, in devboxen-web
(tab "Claude's screen"; below). Browsers can run headed or headless; nothing needs a GPU or a monitor. Fonts
include Noto (CJK, color emoji) so pages and screenshots render properly; `/dev/shm` is 2 GB
(Chrome needs more than Docker's 64 MB).

- **Claude's browser tools**: the [Playwright MCP server](https://github.com/microsoft/playwright-mcp)
  (`@playwright/mcp`, pinned in the `Dockerfile`, installed globally) is registered for `dev`
  as the user-scope MCP server `playwright`, driving the installed Chrome on `:99`. Claude can
  open pages, click, type, read the console and network, and take screenshots. The
  entrypoint registers it once (marker `~/.config/devbox/playwright-mcp-registered`); remove
  it with `claude mcp remove playwright` and it stays removed.
- **e2e tests run on the devbox itself**: Playwright (`npx playwright install chromium` puts
  browsers in `~/.cache`, which persists), Cypress, Puppeteer etc. find the display and
  Google Chrome (Playwright's `channel: "chrome"`).
- **e2e tests in a project's own containers** (e.g. the `mcr.microsoft.com/playwright`
  image) bring their own browsers and run headless, as anywhere.
- **Node.js** LTS (NodeSource 26.x) is installed system-wide, for the MCP server and tooling.

To see the screen yourself: devboxen-web's tab "Claude's screen", or a screenshot inside:
`import -window root /tmp/screen.png`.

**A browser of your own in the box** (devboxen-web's tab "Browser"): Google Chrome on a second
screen `:98`, with its own profile (`~/.config/devbox-browser`, persistent). It sees the box
as a browser on your laptop sees your laptop: `http://localhost:<port>` is a dev server in the
box, an app's `https://localhost` with a mkcert certificate made in the box is trusted
(mkcert puts its authority into dev's NSS store, which this Chrome reads). Closed, it starts
again. Its screen takes the size of the pane. Keys: it is a Linux Chrome (Ctrl-…); on a Mac
the page sends Cmd-C, Cmd-V, Cmd-A, Cmd-F, Cmd-L… as Ctrl-…, but Cmd-T, Cmd-W, Cmd-N stay
with your laptop's browser: use Ctrl-T, Ctrl-W. Copy (Ctrl-C/Cmd-C) lands in your computer's
clipboard; Cmd-V/Ctrl-V pastes yours. It is a picture stream (VNC): fine for an app's UI,
not for video. Chrome costs a few hundred MB to about 1 GB of the box's memory.

**A box without that browser**: a box whose agent drives its own browser (Claude's screen
`:99`) does not need it. `devboxen browser box@host off` (on the host: `devbox-admin browser
NAME off`; at creation: `--browser off`) keeps `DEVBOX_BROWSER=off` in the box's settings,
and the box gets it when it is created again, as with memory and CPUs: `devboxen deploy
--rebuild-boxes` or `devbox-admin rebuild NAME` (its tmux sessions end). It then runs no
Chrome, no screen `:98` and no `screen.sock` ([`web-services.sh`](../box/web-services.sh));
Claude's screen stays, and the tab "Browser" says that it is switched off. `on` (or no
setting) is the browser as before.

How: Xvnc listens on Unix sockets only (`/run/devbox-vnc/{98,99}.sock`, dev only; no TCP
port), matchbox keeps `:98`'s windows full-screen, and [`web-vnc.js`](../box/web-vnc.js) serves
noVNC's files and bridges the browser's WebSocket to a display, on `screen.sock` and
`watch.sock` in `/run/devbox-web` (Ubuntu's websockify 0.10 does not listen on a Unix
socket). Logs: `/var/log/devbox-xvnc-{98,99}.log`, `/var/log/devbox-web-screen*.log`.


## Projects: the `.devbox` folder

A contract between the devbox and the projects in it: a project carries what it needs from
a devbox in a `.devbox/` folder **next to its compose file** (the Compose project directory;
in a monorepo, that of each compose project). Nothing outside a devbox reads it, so it
changes nothing on a laptop or in CI.

| File | When the devbox acts on it | What it does |
|---|---|---|
| `.devbox/compose.yaml` (or `.yml`) | every `docker compose` in the project | merged on top of the project's own compose files, as the last one |
| `.devbox/on-start` (executable) | every start of the box, **once trusted** | run as `dev` from the project directory: e.g. bring back data that lived in a tmpfs |

More files (a manifest, stop hooks, ports to tunnel) come when a project needs them.

### The compose overlay

**How:** `docker compose` in a box is a small wrapper,
[`compose-overlay.sh`](../box/compose-overlay.sh), installed as the Docker CLI plugin
`/usr/local/lib/docker/cli-plugins/docker-compose`, which the docker CLI finds before the
real one (`/usr/libexec/docker/cli-plugins/docker-compose`). It works out the project as
Compose does (`-f` files and `--project-directory`, else `COMPOSE_FILE` from the
environment or the project's `.env`, else `compose.yaml`/`docker-compose.yml` from the
current directory upwards plus its override file), and appends the overlay with one more
`-f`. So it applies to every caller alike: a shell, a mise task, a script, Claude, and
stacks a project starts with its own `-f` files (an e2e stack gets the overlay too). Relative
paths in the overlay are relative to the project directory, as in any extra compose file;
the overlay should only change services the project's files define. On a terminal, `up`,
`run`, `create`, `build` and `config` say `devbox: with .devbox/compose.yaml`; nothing is
printed into pipes. `DEVBOX_COMPOSE_OVERLAY=0 docker compose …` runs without it, and
`docker compose config` shows the merged result.

**Example: MariaDB in memory** (a faster test database):

```yaml
# .devbox/compose.yaml
services:
    mariadb:
        volumes: !reset []
        tmpfs:
            - /var/lib/mysql:size=8g
```

The data lives as long as the container: a box restart, a host stop (on-demand hosts: often)
or a recreated container starts MariaDB empty. Memory in a tmpfs counts against the box's
memory limit and cannot be reclaimed while the files exist; the `size` cap makes a full
tmpfs an error for MariaDB instead of the box running out of memory.

Give a tmpfs with `tmpfs:`, never as a `type: tmpfs` entry under `volumes:`: when Compose
recreates a container that had a volume at a path the image declares a `VOLUME` (as
MariaDB's `/var/lib/mysql`), it mounts that volume again and the `volumes:` tmpfs is gone,
silently (`docker compose config` still shows it). Docker never lets a volume cover a
`tmpfs:` path. Compose refuses a volume and a tmpfs at the same path, hence the `!reset`.
A stack that already ran with the volume keeps it attached under the tmpfs (unused, but
`docker volume rm` refuses it) until the container is made anew: `docker compose rm -sf
mariadb && docker compose up -d mariadb`, then remove the volume.

Measured with a PHP project's test suite (8 processes) on an EC2 `m8a.2xlarge` with a gp3
data volume: creating 8 test databases (132 migrations, then copies) took 15–18 s on the
volume and 0.8 s on tmpfs; the whole suite went from 366 s to 289 s. What waited on the disk
were the schema changes (every `CREATE TABLE` syncs its file, its directory and the DDL log).
Without a tmpfs, `--innodb-flush-method=nosync --sync-frm=0 --debug-no-sync
--innodb-log-file-buffering=ON --innodb-data-file-buffering=ON` come close and keep the data.

Tests: [`tests/compose-overlay.test.sh`](../box/tests/compose-overlay.test.sh), run inside a box
(`bash compose-overlay.test.sh`): throwaway projects for every way of naming the files.

### Start hooks

A project's executable `.devbox/on-start` runs at **every start of the box**: `devboxen start`,
a rebuild or redeploy, and a start of the host (an on-demand host: every time it is started). It runs as `dev`, from the project directory, with `DEVBOX_HOOK=on-start`,
once the box's Docker answers; the project's containers may still be coming back by their
restart policies, so a hook waits for what it needs. No terminal and no stdin (nobody is
connected at boot); git and gh work, with the GitHub tokens. A hook must be
idempotent: it also runs when nothing was lost. Hooks run one after another, each at most
30 minutes (`DEVBOX_HOOK_TIMEOUT`).

**Trust.** Unlike an overlay, which takes effect only when you run `docker compose` in the
project yourself, a hook runs on its own: a repo cloned into the box (by you, or by Claude
reading some code) would run code at the next start. So a hook runs only once trusted as it
is now, and stops running when it changes (a pull, a branch switch) until it is trusted
again. Like `direnv allow` or `mise trust`, the trust covers the hook file, not the code it
calls. The decisions are in `~/.config/devbox/trusted-hooks`.

[`devbox-hooks`](../box/devbox-hooks.sh), inside a box:

```bash
devbox-hooks status          # every project with a hook: trust, last run, result, log
devbox-hooks trust [DIR]     # trust the hook of DIR's project (default: the current one); prints it
devbox-hooks deny [DIR]      # never run it, and stop mentioning it at login
devbox-hooks untrust [DIR]   # forget the decision
devbox-hooks run [DIR]       # run it now (trusted or not: you asked), output on the terminal
devbox-hooks log [DIR]       # its log (~/.local/state/devbox/hooks/)
```

A login shell prints one line per hook that failed, timed out, still runs, or was skipped
as untrusted or changed. Projects are found under `/home/dev`, at most 6 levels deep
(`node_modules`, `vendor`, `.git` and tool caches skipped). The entrypoint starts the
runner (`devbox-hooks boot`, its own output in `/var/log/devbox-hooks.log`).

**Example**: if the stack runs and the dev database is missing, which on a tmpfs it is after
every start, the hook loads the fixtures; otherwise it changes nothing.

Tests: [`tests/devbox-hooks.test.sh`](../box/tests/devbox-hooks.test.sh), run inside a box: trust,
change, deny, failure, time limit, the lock, discovery and the login notice, in a temporary
directory of their own.

## What persists, what not

| Volume | Holds | Survives |
|---|---|---|
| `devbox-<name>_home` → `/home/dev` | checkouts, Claude Code settings + history, gh login, shell config | stop/start, rebuild, redeploy; **not** destroy |
| `devbox-<name>_docker` → `/var/lib/docker` | the box's Docker: images, containers, volumes, build cache | stop/start, rebuild, redeploy; **not** destroy |

Anything else (e.g. packages installed with `sudo apt`) is gone when the container is
recreated: put lasting tools into the [`Dockerfile`](../box/Dockerfile). `/home/dev` is seeded from
the image only when the volume is first created, so a newer Claude Code, Codex or mise in the image
does not replace the installed one (update them in the box), and a box made before Codex or
mise was in the image does not get them on a rebuild (install them there with their installers,
for mise also the `~/.bashrc` line; see the [`Dockerfile`](../box/Dockerfile)).

**Disk:** each box's Docker writes to the host's disk, and a full disk stops everything. Its
build cache is garbage-collected at 20 GB per box and container logs are capped
([`daemon.json`](../box/daemon.json)); images and volumes are not. Check with
`docker system df` inside, clean with `docker system prune`.

Inner networks come from `10.200.0.0/16` (`docker0`: `10.199.0.1/24`), so they never
collide with the host's `172.16.0.0/12` Docker networks.

## Files (`box/`)

| File | |
|---|---|
| `docker-compose.yaml` | one box (project `devbox-${DEVBOX_NAME}`): Sysbox runtime, limits, volumes, seccomp, the shared tokens and devboxen-web mounts, bridge `dbx-<name>` |
| `Dockerfile` | Ubuntu 24.04, Docker (Ubuntu build, like the host) + compose + buildx, git, gh, tmux, Google Chrome + fonts, Xvnc + noVNC + matchbox, Node.js + Playwright MCP, code-server + ttyd, Claude Code (+ the token wrapper), GitHub over HTTPS (`/etc/gitconfig`), the `dev` user |
| `gh-wrapper.sh`, `git-credential-github.sh` | `gh` and git's credential helper in a box: the GitHub token of the repository's owner |
| `claude-wrapper.sh` | `claude` in a box: logs in with the shared token, then runs Claude Code |
| `web-attach.sh`, `web-api.js` | devboxen-web in the box: the browser terminal's tmux attach, the session list |
| `web-vnc.js` | devboxen-web in the box: noVNC's files and the WebSocket to a screen (`:98`, `:99`), on a Unix socket |
| `web-services.sh` | devboxen-web in the box: starts code-server, ttyd, the session API, Claude's screen's bridge and (unless `DEVBOX_BROWSER=off`) the box's Chrome on `:98` with its bridge; sourced by the entrypoint |
| `tmux.conf` | tmux for the persistent sessions (Esc without delay, mouse, OSC 52 clipboard) |
| `entrypoint.sh` | MPTCP off + firewall in the devbox's namespace, the screen `:99` (Xvnc), devboxen-web's services (`web-services.sh`), the one-time Playwright MCP registration, the start hooks (in the background), then `exec dockerd` |
| `daemon.json` | the inner Docker: address pools, log cap, build-cache GC |
| `compose-overlay.sh` | `docker compose` in a box: adds a project's `.devbox/compose.yaml` (the `.devbox` contract) |
| `tests/compose-overlay.test.sh` | its tests, run inside a box |
| `devbox-hooks.sh`, `profile-devbox-hooks.sh` | the start hooks of the `.devbox` contract (`/usr/local/bin/devbox-hooks`), and their notice in login shells |
| `tests/devbox-hooks.test.sh` | their tests, run inside a box |
| `seccomp.json`, `seccomp/generate.sh` | the seccomp profile and how it is made |
| `../host/bin/devbox`, `../host/bin/devbox-admin` | host side: enter a box; manage boxes and the shared tokens (`ansible/host.yml`) |
