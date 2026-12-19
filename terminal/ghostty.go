package terminal

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/irskep/automate-terminal/exec"
)

//go:embed ghostty.applescript
var ghosttyScript string

// Ghostty uses the native macOS scripting dictionary introduced in 1.3.
type Ghostty struct {
	Base
	AppleScript *exec.AppleScript
	Runner      *exec.Runner
}

func (g *Ghostty) DisplayName() string { return "Ghostty" }
func (g *Ghostty) Detect(program string) bool {
	return program == "ghostty" && g.AppleScript.Available()
}

func (g *Ghostty) GetCapabilities() Capabilities {
	return Capabilities{
		CanCreateTabs: true, CanCreateWindows: true, CanListSessions: true,
		CanSwitchToSession: true, CanDetectSessionID: true, CanDetectWorkingDirectory: true,
		CanPasteCommands: true, CanRunInActiveSession: true,
	}
}

// Keep paths and shell input separate from the AppleScript source.
func ghosttyArgs(op, target string, script *string) []string {
	input := ""
	if script != nil {
		input = *script
	}
	return []string{"osascript", "-e", ghosttyScript, op, target, input}
}

func (g *Ghostty) run(op, target string, script *string) error {
	if err := g.Runner.RunMutating(ghosttyArgs(op, target, script)); err != nil {
		return fmt.Errorf("Ghostty %s failed (requires Ghostty 1.3+ and macOS Automation permission): %w", op, err)
	}
	return nil
}

func (g *Ghostty) OpenNewTab(dir string, script *string) error {
	return g.run("tab", dir, script)
}

func (g *Ghostty) OpenNewWindow(dir string, script *string) error {
	return g.run("window", dir, script)
}

func (g *Ghostty) RunInActiveSession(command string) error {
	return g.run("input", os.Getenv("GHOSTTY_SURFACE_ID"), &command)
}

func (g *Ghostty) GetCurrentSessionID() *string {
	if id := os.Getenv("GHOSTTY_SURFACE_ID"); id != "" {
		return &id
	}
	id, ok := g.Runner.RunOutput(ghosttyArgs("current", "", nil))
	if !ok || id == "" {
		return nil
	}
	return &id
}

func (g *Ghostty) ListSessions() []Session {
	output, ok := g.Runner.RunOutput(ghosttyArgs("list", "", nil))
	if !ok {
		return nil
	}
	var sessions []Session
	for line := range strings.SplitSeq(output, "\n") {
		id, dir, _ := strings.Cut(line, "\t")
		if id != "" {
			sessions = append(sessions, Session{SessionID: id, WorkingDirectory: dir})
		}
	}
	return sessions
}

func (g *Ghostty) SessionExists(id string) bool {
	for _, s := range g.ListSessions() {
		if s.SessionID == id {
			return true
		}
	}
	return false
}

func (g *Ghostty) FindSessionByWorkingDirectory(dir string, subdirs bool) *string {
	return findSessionByDir(g.ListSessions(), dir, subdirs)
}

func (g *Ghostty) SwitchToSession(id string, script *string) error {
	if id == "" {
		return fmt.Errorf("missing Ghostty terminal ID")
	}
	return g.run("focus", id, script)
}

func (g *Ghostty) SwitchToSessionByWorkingDirectory(dir string, script *string) error {
	id := g.FindSessionByWorkingDirectory(dir, false)
	if id == nil {
		return fmt.Errorf("no Ghostty terminal in %q", dir)
	}
	return g.SwitchToSession(*id, script)
}

var _ Terminal = (*Ghostty)(nil)
