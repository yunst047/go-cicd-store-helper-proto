// Package android implements Google Play Store publishing, equivalent to
// fastlane's "supply" action, built on the androidpublisher/v3 API.
package android

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

// ReleaseStatus mirrors the values accepted by the Edits.Tracks API.
type ReleaseStatus string

const (
	StatusCompleted  ReleaseStatus = "completed"
	StatusInProgress ReleaseStatus = "inProgress"
	StatusHalted     ReleaseStatus = "halted"
	StatusDraft      ReleaseStatus = "draft"
)

// Client wraps an authenticated androidpublisher service for one package.
type Client struct {
	svc         *androidpublisher.Service
	PackageName string
}

// NewClient builds a Client authenticated with a service account JSON key
// file (the same key used for Play Console API access in fastlane's supply).
func NewClient(ctx context.Context, credentialsFile, packageName string) (*Client, error) {
	if packageName == "" {
		return nil, fmt.Errorf("android: package name is required")
	}
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("android: reading credentials file: %w", err)
	}
	creds, err := google.CredentialsFromJSON(ctx, data, androidpublisher.AndroidpublisherScope)
	if err != nil {
		return nil, fmt.Errorf("android: parsing service account credentials: %w", err)
	}
	svc, err := androidpublisher.NewService(ctx, option.WithCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("android: creating androidpublisher service: %w", err)
	}
	return &Client{svc: svc, PackageName: packageName}, nil
}

// ReleaseNotes maps a Play Console locale (e.g. "en-US") to release note text.
type ReleaseNotes map[string]string

// UploadOptions configures a single upload+release edit.
type UploadOptions struct {
	// FilePath to the .aab or .apk artifact to upload.
	FilePath string
	// Track to release to, e.g. "internal", "alpha", "beta", "production",
	// or a named custom track.
	Track string
	// Status of the release. Defaults to StatusCompleted.
	Status ReleaseStatus
	// ReleaseNotes per locale. Optional.
	ReleaseNotes ReleaseNotes
	// UserFraction is the staged-rollout fraction (0,1]. Only used when
	// Status is StatusInProgress or StatusHalted. 0 means unset (full rollout).
	UserFraction float64
	// InAppUpdatePriority (0-5). 0 means unset.
	InAppUpdatePriority int64
	// ValidateOnly runs edits.validate instead of edits.commit, mirroring
	// `fastlane supply --validate_only`.
	ValidateOnly bool
}

// UploadResult reports what got published.
type UploadResult struct {
	EditID      string
	VersionCode int64
	Track       string
}

// Upload creates a new edit, uploads the artifact, assigns it to a track,
// and commits (or validates) the edit — the equivalent of a full
// `fastlane supply` run.
func (c *Client) Upload(ctx context.Context, opts UploadOptions) (*UploadResult, error) {
	if opts.FilePath == "" {
		return nil, fmt.Errorf("android: file path is required")
	}
	if opts.Track == "" {
		return nil, fmt.Errorf("android: track is required")
	}
	status := opts.Status
	if status == "" {
		status = StatusCompleted
	}

	edit, err := c.svc.Edits.Insert(c.PackageName, &androidpublisher.AppEdit{}).
		Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("android: creating edit: %w", err)
	}
	editID := edit.Id

	versionCode, err := c.uploadArtifact(ctx, editID, opts.FilePath)
	if err != nil {
		return nil, fmt.Errorf("android: uploading artifact: %w", err)
	}

	release := &androidpublisher.TrackRelease{
		Status:       string(status),
		VersionCodes: []int64{versionCode},
		ReleaseNotes: toAPIReleaseNotes(opts.ReleaseNotes),
	}
	if opts.UserFraction > 0 {
		release.UserFraction = opts.UserFraction
		release.ForceSendFields = append(release.ForceSendFields, "UserFraction")
	}
	if opts.InAppUpdatePriority > 0 {
		release.InAppUpdatePriority = opts.InAppUpdatePriority
	}

	track := &androidpublisher.Track{
		Track:    opts.Track,
		Releases: []*androidpublisher.TrackRelease{release},
	}
	if _, err := c.svc.Edits.Tracks.Update(c.PackageName, editID, opts.Track, track).
		Context(ctx).Do(); err != nil {
		return nil, fmt.Errorf("android: updating track %q: %w", opts.Track, err)
	}

	if opts.ValidateOnly {
		if _, err := c.svc.Edits.Validate(c.PackageName, editID).Context(ctx).Do(); err != nil {
			return nil, fmt.Errorf("android: validating edit: %w", err)
		}
	} else {
		if _, err := c.svc.Edits.Commit(c.PackageName, editID).Context(ctx).Do(); err != nil {
			return nil, fmt.Errorf("android: committing edit: %w", err)
		}
	}

	return &UploadResult{EditID: editID, VersionCode: versionCode, Track: opts.Track}, nil
}

// uploadArtifact uploads an .aab via Edits.Bundles or an .apk via Edits.Apks
// depending on the file extension, and returns the resulting version code.
func (c *Client) uploadArtifact(ctx context.Context, editID, path string) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("opening artifact: %w", err)
	}
	defer f.Close()

	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".aab":
		bundle, err := c.svc.Edits.Bundles.Upload(c.PackageName, editID).
			Media(f).Context(ctx).Do()
		if err != nil {
			return 0, err
		}
		return bundle.VersionCode, nil
	case ".apk":
		apk, err := c.svc.Edits.Apks.Upload(c.PackageName, editID).
			Media(f).Context(ctx).Do()
		if err != nil {
			return 0, err
		}
		return apk.VersionCode, nil
	default:
		return 0, fmt.Errorf("unsupported artifact type %q (expected .aab or .apk)", ext)
	}
}

func toAPIReleaseNotes(notes ReleaseNotes) []*androidpublisher.LocalizedText {
	if len(notes) == 0 {
		return nil
	}
	out := make([]*androidpublisher.LocalizedText, 0, len(notes))
	for lang, text := range notes {
		out = append(out, &androidpublisher.LocalizedText{Language: lang, Text: text})
	}
	return out
}
