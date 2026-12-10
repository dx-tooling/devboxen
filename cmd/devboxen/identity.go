package main

import (
	"errors"
	"os"
)

// A box's identity (docs/box.md, "A box's identity"): who a box works as, when it stands for
// one person or agent instead of sharing the host's GitHub tokens: its own GitHub tokens, git
// name and address, and environment variables. The lines come on stdin, so that they can be
// piped from wherever they are kept (`sops decrypt … | devboxen identity set brian@vs5`), and
// go straight to `devbox-admin identity BOX set`: never into an argument or a file here.
func (a *app) cmdIdentity(args []string) error {
	const use = "devboxen identity set|status|clear box[@host] (set: the lines on stdin)"
	if len(args) != 2 {
		return errors.New(use)
	}
	sub := args[0]
	t, err := a.parseTarget(args[1])
	if err != nil {
		return err
	}
	if t.box == "" {
		return errors.New("which box? " + use)
	}
	switch sub {
	case "set":
		if isTerminal() {
			return errors.New("devboxen identity set reads the identity's lines from stdin, e.g. a pipe from your secrets (docs/box.md)")
		}
		if err := a.ensureUp(t.host, true); err != nil {
			return err
		}
		return a.adminStdin(t.host, os.Stdin, "identity", t.box, "set")
	case "status", "clear":
		return a.admin(t.host, "identity", t.box, sub)
	}
	return errors.New(use)
}
