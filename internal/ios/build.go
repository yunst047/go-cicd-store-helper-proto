// Package ios implements building and publishing iOS apps to App Store
// Connect, equivalent to fastlane's "gym" + "deliver"/"pilot" actions,
// built on top of the Xcode command-line tools (xcodebuild, xcrun altool).
package ios

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/david8kbr/gofastlane/internal/cliutil"
)

// ArchiveOptions configures an `xcodebuild archive` invocation.
type ArchiveOptions struct {
	// Exactly one of Workspace or Project must be set.
	Workspace string
	Project   string

	Scheme        string
	Configuration string // e.g. "Release". Optional.
	ArchivePath   string // output .xcarchive path

	// ExtraArgs are appended verbatim, e.g. []string{"-destination", "generic/platform=iOS"}.
	ExtraArgs []string

	Stdout io.Writer
	Stderr io.Writer
}

// Archive runs `xcodebuild ... archive`, the equivalent of fastlane's gym
// build step.
func Archive(ctx context.Context, opts ArchiveOptions) error {
	if opts.Scheme == "" {
		return fmt.Errorf("ios: scheme is required")
	}
	if opts.ArchivePath == "" {
		return fmt.Errorf("ios: archive path is required")
	}
	if (opts.Workspace == "") == (opts.Project == "") {
		return fmt.Errorf("ios: exactly one of Workspace or Project must be set")
	}
	if err := cliutil.LookPath("xcodebuild"); err != nil {
		return err
	}

	args := []string{}
	if opts.Workspace != "" {
		args = append(args, "-workspace", opts.Workspace)
	} else {
		args = append(args, "-project", opts.Project)
	}
	args = append(args, "-scheme", opts.Scheme)
	if opts.Configuration != "" {
		args = append(args, "-configuration", opts.Configuration)
	}
	args = append(args, "-archivePath", opts.ArchivePath)
	args = append(args, opts.ExtraArgs...)
	args = append(args, "archive")

	stdout, stderr := resolveStreams(opts.Stdout, opts.Stderr)
	if err := cliutil.RunStreaming(ctx, stdout, stderr, "xcodebuild", args...); err != nil {
		return fmt.Errorf("ios: archive failed: %w", err)
	}
	return nil
}

// ExportOptions configures an `xcodebuild -exportArchive` invocation.
type ExportOptions struct {
	ArchivePath        string
	ExportOptionsPlist string // path to an ExportOptions.plist (method: app-store, signing, etc.)
	ExportPath         string // directory the .ipa is written into

	ExtraArgs []string

	Stdout io.Writer
	Stderr io.Writer
}

// ExportIPA runs `xcodebuild -exportArchive`, the packaging half of
// fastlane's gym, and returns the path to the produced .ipa.
func ExportIPA(ctx context.Context, opts ExportOptions) (string, error) {
	if opts.ArchivePath == "" || opts.ExportOptionsPlist == "" || opts.ExportPath == "" {
		return "", fmt.Errorf("ios: archive path, export options plist, and export path are all required")
	}
	if err := cliutil.LookPath("xcodebuild"); err != nil {
		return "", err
	}

	args := []string{
		"-exportArchive",
		"-archivePath", opts.ArchivePath,
		"-exportOptionsPlist", opts.ExportOptionsPlist,
		"-exportPath", opts.ExportPath,
	}
	args = append(args, opts.ExtraArgs...)

	stdout, stderr := resolveStreams(opts.Stdout, opts.Stderr)
	if err := cliutil.RunStreaming(ctx, stdout, stderr, "xcodebuild", args...); err != nil {
		return "", fmt.Errorf("ios: export failed: %w", err)
	}

	ipaPath, err := findIPA(opts.ExportPath)
	if err != nil {
		return "", fmt.Errorf("ios: export succeeded but no .ipa found: %w", err)
	}
	return ipaPath, nil
}

func findIPA(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".ipa" {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return "", fmt.Errorf("no .ipa file in %s", dir)
}

func resolveStreams(stdout, stderr io.Writer) (io.Writer, io.Writer) {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	return stdout, stderr
}
