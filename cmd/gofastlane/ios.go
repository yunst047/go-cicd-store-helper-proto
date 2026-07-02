package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/david8kbr/gofastlane/internal/ios"
)

func runIOS(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("expected a subcommand: archive, export, upload, validate, release")
	}
	switch args[0] {
	case "archive":
		return iosArchive(args[1:])
	case "export":
		return iosExport(args[1:])
	case "upload":
		return iosUpload(args[1:], false)
	case "validate":
		return iosUpload(args[1:], true)
	case "release":
		return iosRelease(args[1:])
	default:
		return fmt.Errorf("unknown ios subcommand %q", args[0])
	}
}

func iosArchive(args []string) error {
	fs := flag.NewFlagSet("ios archive", flag.ExitOnError)
	workspace := fs.String("workspace", "", "path to .xcworkspace")
	project := fs.String("project", "", "path to .xcodeproj")
	scheme := fs.String("scheme", "", "Xcode scheme to build")
	configuration := fs.String("configuration", "", "build configuration, e.g. Release")
	archivePath := fs.String("archive-path", "", "output .xcarchive path")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx := context.Background()
	if err := ios.Archive(ctx, ios.ArchiveOptions{
		Workspace:     *workspace,
		Project:       *project,
		Scheme:        *scheme,
		Configuration: *configuration,
		ArchivePath:   *archivePath,
	}); err != nil {
		return err
	}
	fmt.Printf("Archived to %s\n", *archivePath)
	return nil
}

func iosExport(args []string) error {
	fs := flag.NewFlagSet("ios export", flag.ExitOnError)
	archivePath := fs.String("archive-path", "", "path to a .xcarchive")
	exportOptionsPlist := fs.String("export-options-plist", "", "path to an ExportOptions.plist")
	exportPath := fs.String("export-path", "", "directory to write the .ipa into")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx := context.Background()
	ipaPath, err := ios.ExportIPA(ctx, ios.ExportOptions{
		ArchivePath:        *archivePath,
		ExportOptionsPlist: *exportOptionsPlist,
		ExportPath:         *exportPath,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Exported %s\n", ipaPath)
	return nil
}

// addAuthFlags registers the App Store Connect auth flags shared by
// upload/validate/release and returns a function that builds an ios.Auth
// from the parsed values.
func addAuthFlags(fs *flag.FlagSet) func() ios.Auth {
	apiKeyID := fs.String("api-key-id", "", "App Store Connect API key ID")
	apiIssuerID := fs.String("api-issuer-id", "", "App Store Connect API issuer ID")
	apiKeyPath := fs.String("api-key-path", "", "path to the AuthKey_<key-id>.p8 file")
	username := fs.String("username", "", "Apple ID username (legacy auth)")
	password := fs.String("password", "", "app-specific password (legacy auth)")
	return func() ios.Auth {
		return ios.Auth{
			APIKeyID:    *apiKeyID,
			APIIssuerID: *apiIssuerID,
			APIKeyPath:  *apiKeyPath,
			Username:    *username,
			Password:    *password,
		}
	}
}

func iosUpload(args []string, validateOnly bool) error {
	name := "ios upload"
	if validateOnly {
		name = "ios validate"
	}
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	ipaPath := fs.String("ipa", "", "path to the .ipa to upload")
	platform := fs.String("platform", string(ios.PlatformIOS), "ios, osx, appletvos, or visionos")
	getAuth := addAuthFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx := context.Background()
	opts := ios.UploadOptions{
		IPAPath:  *ipaPath,
		Platform: ios.PlatformType(*platform),
		Auth:     getAuth(),
	}

	var err error
	if validateOnly {
		err = ios.Validate(ctx, opts)
	} else {
		err = ios.Upload(ctx, opts)
	}
	if err != nil {
		return err
	}

	verb := "Uploaded"
	if validateOnly {
		verb = "Validated"
	}
	fmt.Printf("%s %s\n", verb, *ipaPath)
	return nil
}

func iosRelease(args []string) error {
	fs := flag.NewFlagSet("ios release", flag.ExitOnError)
	workspace := fs.String("workspace", "", "path to .xcworkspace")
	project := fs.String("project", "", "path to .xcodeproj")
	scheme := fs.String("scheme", "", "Xcode scheme to build")
	configuration := fs.String("configuration", "", "build configuration, e.g. Release")
	archivePath := fs.String("archive-path", "", "output .xcarchive path")
	exportOptionsPlist := fs.String("export-options-plist", "", "path to an ExportOptions.plist")
	exportPath := fs.String("export-path", "", "directory to write the .ipa into")
	platform := fs.String("platform", string(ios.PlatformIOS), "ios, osx, appletvos, or visionos")
	getAuth := addAuthFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx := context.Background()

	if err := ios.Archive(ctx, ios.ArchiveOptions{
		Workspace:     *workspace,
		Project:       *project,
		Scheme:        *scheme,
		Configuration: *configuration,
		ArchivePath:   *archivePath,
	}); err != nil {
		return err
	}
	fmt.Printf("Archived to %s\n", *archivePath)

	ipaPath, err := ios.ExportIPA(ctx, ios.ExportOptions{
		ArchivePath:        *archivePath,
		ExportOptionsPlist: *exportOptionsPlist,
		ExportPath:         *exportPath,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Exported %s\n", ipaPath)

	if err := ios.Upload(ctx, ios.UploadOptions{
		IPAPath:  ipaPath,
		Platform: ios.PlatformType(*platform),
		Auth:     getAuth(),
	}); err != nil {
		return err
	}
	fmt.Printf("Uploaded %s\n", ipaPath)
	return nil
}
