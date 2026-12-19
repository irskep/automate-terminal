//go:build !windows

package terminal

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/irskep/automate-terminal/exec"
)

func recordCalls(t *testing.T, name string) func(...string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	t.Setenv("PATH", dir)
	t.Setenv("CALLS", log)
	t.Setenv("RESPONSE", "")
	t.Setenv("FAIL_ON", "")
	if err := os.WriteFile(filepath.Join(dir, name), []byte(`#!/bin/sh
printf '%s\0' "$@" >> "$CALLS"
if [ "$1" = "$FAIL_ON" ]; then exit 1; fi
printf '%s' "$RESPONSE"
`), 0755); err != nil {
		t.Fatal(err)
	}
	return func(want ...string) {
		t.Helper()
		data, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		var got []string
		if len(data) > 0 {
			got = strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00")
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
		if err := os.WriteFile(log, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRexTargetsCreatedBlock(t *testing.T) {
	check := recordCalls(t, "rex")
	t.Setenv("REX_BLOCK", "origin")
	t.Setenv("RESPONSE", `{"block_ids":["new"]}`)
	r := &Rex{Runner: &exec.Runner{}}
	script := "-echo \"$PWD\"; echo 'ok'"
	dir := "/some user's folder"
	if err := r.OpenNewTab(dir, &script); err != nil {
		t.Fatal(err)
	}
	check("window", "new", "-s", "origin", "--cwd", dir, "--json", "send", "-b", "new", "--", script, "send-key", "-b", "new", "enter")
	if err := r.OpenNewWindow(dir, nil); err != nil {
		t.Fatal(err)
	}
	check("window", "new", "-s", "origin", "--cwd", dir, "--json")
	if err := r.RunInActiveSession(script); err != nil {
		t.Fatal(err)
	}
	check("send", "-b", "origin", "--", script, "send-key", "-b", "origin", "enter")
	t.Setenv("FAIL_ON", "send")
	if err := r.RunInActiveSession(script); err == nil {
		t.Fatal("expected failed send")
	}
	check("send", "-b", "origin", "--", script)
}

func TestRexNoUntargetedInput(t *testing.T) {
	check := recordCalls(t, "rex")
	t.Setenv("REX_BLOCK", "")
	r := &Rex{Runner: &exec.Runner{}}
	script := "pwd"
	if err := r.RunInActiveSession(script); err == nil {
		t.Fatal("missing block")
	}
	check()
	for _, output := range []string{"bad", `{}`, `{"block_ids":[""]}`, `{"block_ids":["a","b"]}`} {
		t.Setenv("RESPONSE", output)
		if err := r.OpenNewTab("/dir", &script); err == nil {
			t.Fatal("expected invalid block")
		}
		check("window", "new", "--cwd", "/dir", "--json")
	}
	r.Runner.DryRun = true
	if err := r.OpenNewTab("/dir", &script); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestGhosttyNativeActions(t *testing.T) {
	check := recordCalls(t, "osascript")
	g := &Ghostty{Runner: &exec.Runner{}}
	dir := "/some user's \"project\""
	script := "echo \"$PWD\"\necho 'test'"
	if err := g.OpenNewTab(dir, &script); err != nil {
		t.Fatal(err)
	}
	check("-e", ghosttyScript, "tab", dir, script)
	if err := g.OpenNewWindow(dir, nil); err != nil {
		t.Fatal(err)
	}
	check("-e", ghosttyScript, "window", dir, "")
	t.Setenv("GHOSTTY_SURFACE_ID", "caller")
	if err := g.RunInActiveSession(script); err != nil {
		t.Fatal(err)
	}
	check("-e", ghosttyScript, "input", "caller", script)
	t.Setenv("RESPONSE", "other\t"+dir+"-other\nchild\t"+dir+"/src\nmatch\t"+dir+"\n")
	id := g.FindSessionByWorkingDirectory(dir, true)
	if id == nil || *id != "match" {
		t.Fatal("expected exact match")
	}
	check("-e", ghosttyScript, "list", "", "")
	if err := g.SwitchToSession(*id, &script); err != nil {
		t.Fatal(err)
	}
	check("-e", ghosttyScript, "focus", "match", script)
	t.Setenv("FAIL_ON", "-e")
	if err := g.OpenNewTab(dir, nil); err == nil {
		t.Fatal("expected osascript failure")
	}
	check("-e", ghosttyScript, "tab", dir, "")
}
