// devboxen-web: the devboxes in the browser. See docs/web.md.
//
// One program, two roles, set by the environment:
//
//   - front (one host, behind Caddy or a reverse proxy of your own): serves the UI, checks the password
//     (an htpasswd file, bcrypt), lists the boxes of every host and proxies each box's VS Code
//     (code-server) and terminal (ttyd) to the browser. Its own host's boxes it reaches through
//     their Unix sockets, every other host through that host's backend (a socket that an SSH
//     tunnel forwards, see ansible/web.yml).
//   - backend (every other host): the same for its own boxes only, on 127.0.0.1, without a
//     password; only the front's tunnel reaches it.
//
// Inside each box, code-server, ttyd and a small session API listen on Unix sockets in
// /run/devbox-web, which is the host directory <DEVBOX_WEB_DIR>/boxes/<box>
// (box/). Nothing of a box is reachable over the network.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// Box and host names as devbox-admin and the inventory allow them.
var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,10}$`)

type config struct {
	self       string   // this host's devboxen name
	listen     string   // host:port
	webDir     string   // boxes/<box>/*.sock, hosts/<host>.sock
	boxesDir   string   // devbox-admin's box settings (<box>.env)
	remotes    []string // other hosts, reached through webDir/hosts/<host>.sock
	htpasswd   string   // empty: no password (only allowed on a loopback address)
	sessionKey string   // signs the session cookies (with the password file); empty: made at start
	// Origins besides the interface's own that may frame a box's terminal (https://host[:port]).
	termFrameAncestors []string
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() (config, error) {
	c := config{
		self:       env("DEVBOX_WEB_HOST", ""),
		listen:     env("DEVBOX_WEB_LISTEN", "127.0.0.1:7700"),
		webDir:     env("DEVBOX_WEB_DIR", "/srv/devbox-web"),
		boxesDir:   env("DEVBOX_WEB_BOXES", "/srv/devbox-boxes"),
		htpasswd:   env("DEVBOX_WEB_HTPASSWD", ""),
		sessionKey: env("DEVBOX_WEB_SESSION_KEY", ""),
	}
	if c.self == "" {
		// The host's name as ansible/host.yml writes it.
		b, err := os.ReadFile(env("DEVBOX_WEB_HOST_FILE", "/etc/devbox-host"))
		if err != nil {
			return c, fmt.Errorf("DEVBOX_WEB_HOST is not set and %v", err)
		}
		c.self = strings.TrimSpace(string(b))
	}
	if !nameRE.MatchString(c.self) {
		return c, fmt.Errorf("invalid host name %q", c.self)
	}
	for _, r := range strings.Fields(strings.ReplaceAll(os.Getenv("DEVBOX_WEB_REMOTES"), ",", " ")) {
		if !nameRE.MatchString(r) || r == c.self {
			return c, fmt.Errorf("invalid remote host %q", r)
		}
		c.remotes = append(c.remotes, r)
	}
	for _, o := range strings.Fields(strings.ReplaceAll(os.Getenv("DEVBOX_WEB_TERM_FRAME_ANCESTORS"), ",", " ")) {
		if !isOrigin(o) {
			return c, fmt.Errorf("invalid origin %q in DEVBOX_WEB_TERM_FRAME_ANCESTORS: https://host[:port]", o)
		}
		c.termFrameAncestors = append(c.termFrameAncestors, o)
	}
	if c.htpasswd == "" {
		host, _, err := net.SplitHostPort(c.listen)
		if err != nil {
			return c, err
		}
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			return c, errors.New("without DEVBOX_WEB_HTPASSWD, DEVBOX_WEB_LISTEN must be a loopback address")
		}
	}
	return c, nil
}

func main() {
	log.SetFlags(0)
	c, err := loadConfig()
	if err != nil {
		log.Fatalf("devbox-web: %v", err)
	}
	s := newServer(c)

	var h http.Handler = s.routes()
	if c.htpasswd != "" {
		a, err := newAuth(c.htpasswd, c.sessionKey)
		if err != nil {
			log.Fatalf("devbox-web: %v", err)
		}
		h = a.wrap(h)
	}
	h = sameOrigin(h)

	srv := &http.Server{
		Addr:              c.listen,
		Handler:           h,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       5 * time.Minute,
		// No read/write timeouts: terminals and VS Code hold their WebSockets for hours.
	}
	mode := "backend"
	if c.htpasswd != "" {
		mode = "front"
	}
	log.Printf("devbox-web: %s for host %s on %s (remotes: %v)", mode, c.self, c.listen, c.remotes)
	log.Fatal(srv.ListenAndServe())
}

// sameOrigin refuses requests a foreign web page makes with the browser's stored password:
// WebSockets (no CORS for them) and anything that changes state. Browsers always send Origin
// with those; tools without a browser send none.
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions
		upgrade := strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
		if origin := r.Header.Get("Origin"); origin != "" && (upgrade || !safe) {
			if !originMatches(origin, r.Host) {
				http.Error(w, "cross-origin request refused", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func originMatches(origin, host string) bool {
	i := strings.Index(origin, "://")
	if i < 0 {
		return false
	}
	return strings.EqualFold(origin[i+3:], host)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// dialUnix connects to a socket, refusing anything that is not one (a box could put a
// symlink where its socket belongs).
func dialUnix(ctx context.Context, path string) (net.Conn, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSocket == 0 {
		return nil, fmt.Errorf("%s is not a socket", path)
	}
	var d net.Dialer
	return d.DialContext(ctx, "unix", path)
}

// isOrigin: a web origin, scheme://host[:port] and nothing else, as a CSP source expression
// takes it into a header.
func isOrigin(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil &&
		u.Path == "" && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.Opaque == "" &&
		u.String() == s && originHost.MatchString(u.Host)
}

var originHost = regexp.MustCompile(`^[A-Za-z0-9.-]+(:[0-9]{1,5})?$`)
