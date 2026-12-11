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

func TestCreateAdminArgs(t *testing.T) {
	got := createAdminArgs("brian", map[string]string{"mem": "8g", "browser": "off"})
	want := []string{"create", "brian", "--mem", "8g", "--browser", "off"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := createAdminArgs("main", map[string]string{}); !reflect.DeepEqual(got, []string{"create", "main"}) {
		t.Errorf("without options: got %q", got)
	}
}

func TestBrowserArgs(t *testing.T) {
	for _, c := range []struct {
		in     []string
		target string
		rest   []string
		ok     bool
	}{
		{[]string{"brian@vs5"}, "brian@vs5", nil, true},
		{[]string{"brian@vs5", "off"}, "brian@vs5", []string{"off"}, true},
		{[]string{"brian", "on"}, "brian", []string{"on"}, true},
		{[]string{"brian", "maybe"}, "", nil, false},
		{[]string{}, "", nil, false},
		{[]string{"a", "off", "b"}, "", nil, false},
	} {
		target, rest, err := browserArgs(c.in)
		if (err == nil) != c.ok || target != c.target || !reflect.DeepEqual(rest, c.rest) {
			t.Errorf("%q: %q %q %v", c.in, target, rest, err)
		}
	}
}
