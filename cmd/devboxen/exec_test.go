package main

import (
	"reflect"
	"testing"
)

func TestExecArgs(t *testing.T) {
	for _, c := range []struct {
		in      []string
		target  string
		command []string
		ok      bool
	}{
		{[]string{"brian@vs5", "--", "bash", "-lc", "echo hi"}, "brian@vs5", []string{"bash", "-lc", "echo hi"}, true},
		{[]string{"brian", "uptime"}, "brian", []string{"uptime"}, true},
		{[]string{"brian@vs5", "--", "--version"}, "brian@vs5", []string{"--version"}, true},
		{[]string{"brian@vs5"}, "", nil, false},
		{[]string{"brian@vs5", "--"}, "", nil, false},
		{[]string{}, "", nil, false},
	} {
		target, command, err := execArgs(c.in)
		if (err == nil) != c.ok || target != c.target || !reflect.DeepEqual(command, c.command) {
			t.Errorf("%q: %q %q %v", c.in, target, command, err)
		}
	}
}

func TestExecRemote(t *testing.T) {
	got := execRemote("devbox", "brian", []string{"bash", "-lc", "tmux new -d -s lpda 'x'; echo $HOME"})
	want := `devbox -b brian -- bash -lc 'tmux new -d -s lpda '\''x'\''; echo $HOME'`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
