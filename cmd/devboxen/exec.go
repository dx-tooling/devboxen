package main

import (
	"errors"
	"os"
)

const execUse = "devboxen exec box[@host] [--] command [arg…]"

// `devboxen exec`: one command in a box as dev, without a terminal or a tmux session, its
// stdin, stdout and exit status passed through: for scripts on this machine that work in a
// box (docs/box.md, "Scripts"). The host's devbox runs it directly, as it does any command
// without a terminal; it is not a login shell (`bash -lc …` gives one, with the box's
// identity in its environment).
func (a *app) cmdExec(args []string) error {
	target, command, err := execArgs(args)
	if err != nil {
		return err
	}
	t, err := a.parseTarget(target)
	if err != nil {
		return err
	}
	if t.box == "" {
		return errors.New("which box? " + execUse)
	}
	if err := a.ensureUp(t.host, true); err != nil {
		return err
	}
	cmd := sshCmd(t.host, []string{"-T", "-o", "BatchMode=yes"}, execRemote(a.remoteDevbox, t.box, command))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return exitErr(cmd.Run())
}

// execArgs splits `devboxen exec` arguments: box[@host], then the command ("--" before it optional).
func execArgs(args []string) (target string, command []string, err error) {
	if len(args) < 2 {
		return "", nil, errors.New(execUse)
	}
	command = args[1:]
	if command[0] == "--" {
		command = command[1:]
	}
	if len(command) == 0 {
		return "", nil, errors.New(execUse)
	}
	return args[0], command, nil
}

// execRemote is the command line the host runs for `devboxen exec`.
func execRemote(devbox, box string, command []string) string {
	return remoteCommand(append([]string{devbox, "-b", box, "--"}, command...)...)
}
