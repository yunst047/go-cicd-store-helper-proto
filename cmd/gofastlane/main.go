// Command gofastlane is a small fastlane-alike: it builds and publishes
// mobile apps to the Google Play Store and Apple App Store from the
// command line.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "android":
		err = runAndroid(os.Args[2:])
	case "ios":
		err = runIOS(os.Args[2:])
	case "help", "-h", "--help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `gofastlane - upload mobile apps to the Play Store and App Store

Usage:
  gofastlane android upload    Upload an .aab/.apk and release it to a track
  gofastlane android validate  Validate an upload without publishing it
  gofastlane ios archive       Build an .xcarchive with xcodebuild
  gofastlane ios export        Export a .ipa from an .xcarchive
  gofastlane ios upload        Upload a .ipa to App Store Connect
  gofastlane ios validate      Validate a .ipa against App Store Connect
  gofastlane ios release       archive + export + upload in one step

Run 'gofastlane <command> <subcommand> -h' for flags on a given subcommand.
`)
}
