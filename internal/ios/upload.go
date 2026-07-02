package ios

import (
	"context"
	"fmt"
	"io"

	"github.com/david8kbr/gofastlane/internal/cliutil"
)

// PlatformType is the --type value altool expects.
type PlatformType string

const (
	PlatformIOS      PlatformType = "ios"
	PlatformOSX      PlatformType = "osx"
	PlatformTVOS     PlatformType = "appletvos"
	PlatformVisionOS PlatformType = "visionos"
)

// Auth selects how altool authenticates against App Store Connect. Prefer
// APIKey (App Store Connect API key) — username/password with an
// app-specific password is supported for parity with older fastlane setups
// but is deprecated by Apple.
type Auth struct {
	// APIKeyID and APIIssuerID authenticate via the App Store Connect API.
	APIKeyID    string
	APIIssuerID string
	// APIKeyPath is the local path to the AuthKey_<APIKeyID>.p8 file. It
	// will be installed into ~/.appstoreconnect/private_keys if not
	// already present there under the name altool expects.
	APIKeyPath string

	// Username/Password (an app-specific password) is the legacy auth path.
	Username string
	Password string
}

func (a Auth) validate() error {
	usingAPIKey := a.APIKeyID != "" || a.APIIssuerID != "" || a.APIKeyPath != ""
	usingPassword := a.Username != "" || a.Password != ""
	switch {
	case usingAPIKey && usingPassword:
		return fmt.Errorf("ios: specify either an API key or username/password, not both")
	case usingAPIKey:
		if a.APIKeyID == "" || a.APIIssuerID == "" || a.APIKeyPath == "" {
			return fmt.Errorf("ios: API key auth requires APIKeyID, APIIssuerID, and APIKeyPath")
		}
	case usingPassword:
		if a.Username == "" || a.Password == "" {
			return fmt.Errorf("ios: password auth requires Username and Password")
		}
	default:
		return fmt.Errorf("ios: no authentication provided")
	}
	return nil
}

func (a Auth) args() ([]string, error) {
	if err := a.validate(); err != nil {
		return nil, err
	}
	if a.APIKeyID != "" {
		if err := installAPIKey(a.APIKeyPath, a.APIKeyID); err != nil {
			return nil, fmt.Errorf("installing API key: %w", err)
		}
		return []string{"--apiKey", a.APIKeyID, "--apiIssuer", a.APIIssuerID}, nil
	}
	return []string{"--username", a.Username, "--password", a.Password}, nil
}

// UploadOptions configures an `xcrun altool --upload-app` invocation.
type UploadOptions struct {
	IPAPath  string
	Platform PlatformType // defaults to PlatformIOS
	Auth     Auth

	Stdout io.Writer
	Stderr io.Writer
}

// Upload ships a built .ipa to App Store Connect via
// `xcrun altool --upload-app`, the equivalent of fastlane's
// `pilot upload`/`deliver`.
func Upload(ctx context.Context, opts UploadOptions) error {
	return runAltool(ctx, "--upload-app", opts.IPAPath, opts.Platform, opts.Auth, opts.Stdout, opts.Stderr)
}

// ValidateOptions configures an `xcrun altool --validate-app` invocation.
type ValidateOptions = UploadOptions

// Validate checks a built .ipa against App Store Connect without
// submitting it, via `xcrun altool --validate-app`.
func Validate(ctx context.Context, opts ValidateOptions) error {
	return runAltool(ctx, "--validate-app", opts.IPAPath, opts.Platform, opts.Auth, opts.Stdout, opts.Stderr)
}

func runAltool(ctx context.Context, action, ipaPath string, platform PlatformType, auth Auth, stdout, stderr io.Writer) error {
	if ipaPath == "" {
		return fmt.Errorf("ios: ipa path is required")
	}
	if platform == "" {
		platform = PlatformIOS
	}
	if err := cliutil.LookPath("xcrun"); err != nil {
		return err
	}

	authArgs, err := auth.args()
	if err != nil {
		return err
	}

	args := append([]string{"altool", action, "-f", ipaPath, "-t", string(platform)}, authArgs...)

	out, errOut := resolveStreams(stdout, stderr)
	if err := cliutil.RunStreaming(ctx, out, errOut, "xcrun", args...); err != nil {
		return fmt.Errorf("ios: %s failed: %w", action, err)
	}
	return nil
}
