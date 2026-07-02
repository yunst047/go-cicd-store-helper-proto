// Package cliutil holds small helpers shared by the android and ios
// packages for shelling out to external command-line tools.
package cliutil

import (
	"context"
	"fmt"
	"io"
	"os/exec"
)

// RunStreaming executes name with args, streaming stdout/stderr to the
// provided writers as the process runs (rather than buffering), which is
// how fastlane surfaces xcodebuild/altool progress to the terminal.
func RunStreaming(ctx context.Context, stdout, stderr io.Writer, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("running %s: %w", name, err)
	}
	return nil
}

// LookPath reports whether a command is available, with a friendlier error
// than exec.Command produces on its own.
func LookPath(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("required tool %q not found in PATH: %w", name, err)
	}
	return nil
}
