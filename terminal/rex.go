package terminal

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	atexec "github.com/irskep/automate-terminal/exec"
)

// Rex calls a tab a window and a terminal pane a block.
type Rex struct {
	Base
	Runner *atexec.Runner
}

func (r *Rex) DisplayName() string { return "Rex" }

func (r *Rex) Detect(program string) bool {
	_, err := exec.LookPath("rex")
	return os.Getenv("REX_BLOCK") != "" && err == nil
}

func (r *Rex) GetCapabilities() Capabilities {
	return Capabilities{
		CanCreateTabs: true, CanCreateWindows: true, CanDetectSessionID: true,
		CanPasteCommands: true, CanRunInActiveSession: true,
	}
}

func (r *Rex) GetCurrentSessionID() *string {
	id := os.Getenv("REX_BLOCK")
	if id == "" {
		return nil
	}
	return &id
}

func (r *Rex) OpenNewTab(dir string, script *string) error {
	args := []string{"rex", "window", "new"}
	if id := r.GetCurrentSessionID(); id != nil {
		args = append(args, "-s", *id)
	}
	args = append(args, "--cwd", dir, "--json")
	if script == nil || r.Runner.DryRun {
		return r.Runner.RunMutating(args)
	}
	output, ok := r.Runner.RunOutput(args)
	if !ok {
		return fmt.Errorf("rex window new failed")
	}
	var result struct {
		BlockIDs []string `json:"block_ids"`
	}
	if json.Unmarshal([]byte(output), &result) != nil || len(result.BlockIDs) != 1 || result.BlockIDs[0] == "" {
		return fmt.Errorf("Rex created a window but did not return a unique block ID")
	}
	return r.send(result.BlockIDs[0], *script)
}

func (r *Rex) OpenNewWindow(dir string, script *string) error {
	return r.OpenNewTab(dir, script)
}

func (r *Rex) RunInActiveSession(command string) error {
	id := r.GetCurrentSessionID()
	if id == nil {
		return fmt.Errorf("REX_BLOCK is unset")
	}
	return r.send(*id, command)
}

func (r *Rex) send(id, command string) error {
	if err := r.Runner.RunMutating([]string{"rex", "send", "-b", id, "--", command}); err != nil {
		return err
	}
	return r.Runner.RunMutating([]string{"rex", "send-key", "-b", id, "enter"})
}

var _ Terminal = (*Rex)(nil)
