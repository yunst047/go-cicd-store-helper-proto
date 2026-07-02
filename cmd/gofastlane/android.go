package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/david8kbr/gofastlane/internal/android"
)

// localeMap implements flag.Value, accumulating repeated -release-notes
// "locale=text" flags into a map, e.g.:
//
//	-release-notes "en-US=Bug fixes" -release-notes "th-TH=แก้ไขข้อบกพร่อง"
type localeMap map[string]string

func (m localeMap) String() string {
	parts := make([]string, 0, len(m))
	for k, v := range m {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, ",")
}

func (m localeMap) Set(s string) error {
	locale, text, ok := strings.Cut(s, "=")
	if !ok {
		return fmt.Errorf("expected LOCALE=TEXT, got %q", s)
	}
	m[locale] = text
	return nil
}

func runAndroid(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("expected a subcommand: upload, validate")
	}
	switch args[0] {
	case "upload":
		return androidUpload(args[1:], false)
	case "validate":
		return androidUpload(args[1:], true)
	default:
		return fmt.Errorf("unknown android subcommand %q", args[0])
	}
}

func androidUpload(args []string, forceValidate bool) error {
	fs := flag.NewFlagSet("android upload", flag.ExitOnError)
	credentials := fs.String("credentials", os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"), "path to Play Console service account JSON key")
	packageName := fs.String("package", "", "Android application ID, e.g. com.example.app")
	file := fs.String("file", "", "path to the .aab or .apk to upload")
	track := fs.String("track", "internal", "Play Console track: internal, alpha, beta, production, or a custom track")
	status := fs.String("status", "completed", "release status: completed, inProgress, halted, draft")
	rollout := fs.Float64("rollout", 0, "staged rollout fraction, e.g. 0.1 for 10% (only for inProgress/halted)")
	priority := fs.Int64("update-priority", 0, "in-app update priority, 0-5")
	validateOnly := fs.Bool("validate-only", forceValidate, "validate the edit without committing it")
	notes := localeMap{}
	fs.Var(notes, "release-notes", "release notes as LOCALE=TEXT, repeatable")
	notesFile := fs.String("release-notes-file", "", "read release notes for a single locale from a file")
	notesLocale := fs.String("release-notes-locale", "en-US", "locale to use with -release-notes-file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *credentials == "" {
		return fmt.Errorf("-credentials (or GOOGLE_APPLICATION_CREDENTIALS) is required")
	}
	if *packageName == "" {
		return fmt.Errorf("-package is required")
	}
	if *file == "" {
		return fmt.Errorf("-file is required")
	}

	if *notesFile != "" {
		data, err := os.ReadFile(*notesFile)
		if err != nil {
			return fmt.Errorf("reading -release-notes-file: %w", err)
		}
		notes[*notesLocale] = string(data)
	}

	ctx := context.Background()
	client, err := android.NewClient(ctx, *credentials, *packageName)
	if err != nil {
		return err
	}

	result, err := client.Upload(ctx, android.UploadOptions{
		FilePath:            *file,
		Track:               *track,
		Status:              android.ReleaseStatus(*status),
		ReleaseNotes:        android.ReleaseNotes(notes),
		UserFraction:        *rollout,
		InAppUpdatePriority: *priority,
		ValidateOnly:        *validateOnly,
	})
	if err != nil {
		return err
	}

	verb := "Released"
	if *validateOnly {
		verb = "Validated"
	}
	fmt.Printf("%s version code %d to track %q (edit %s)\n", verb, result.VersionCode, result.Track, result.EditID)
	return nil
}
