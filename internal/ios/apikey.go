package ios

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// installAPIKey copies an App Store Connect API private key (.p8) into
// ~/.appstoreconnect/private_keys/AuthKey_<keyID>.p8 if it isn't already
// there under that name, which is the location altool/xcrun searches for
// API-key authentication. This mirrors what fastlane's App Store Connect
// API key handling does under the hood.
func installAPIKey(srcPath, keyID string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolving home directory: %w", err)
	}
	dir := filepath.Join(home, ".appstoreconnect", "private_keys")
	dest := filepath.Join(dir, fmt.Sprintf("AuthKey_%s.p8", keyID))

	if _, err := os.Stat(dest); err == nil {
		return nil // already installed
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}

	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("opening API key file: %w", err)
	}
	defer src.Close()

	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("writing %s: %w", dest, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, src); err != nil {
		return fmt.Errorf("copying API key to %s: %w", dest, err)
	}
	return nil
}
