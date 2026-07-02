# gofastlane

A small fastlane-alike, in Go: uploads Android builds to the Google Play
Store and iOS builds to the Apple App Store from the command line.

- **Android** — `internal/android`, built on `google.golang.org/api/androidpublisher/v3` (equivalent to fastlane's `supply`).
- **iOS** — `internal/ios`, shells out to the Xcode command-line tools (`xcodebuild`, `xcrun altool`) — equivalent to fastlane's `gym` + `pilot`/`deliver`.

## Build

```sh
go build -o gofastlane ./cmd/gofastlane
```

## Android / Play Store

Requires a Play Console service account JSON key with API access to your
app (Play Console → Setup → API access).

```sh
./gofastlane android upload \
  -credentials service-account.json \
  -package com.example.app \
  -file app-release.aab \
  -track internal \
  -release-notes "en-US=Bug fixes and performance improvements" \
  -release-notes "th-TH=แก้ไขข้อบกพร่องและปรับปรุงประสิทธิภาพ"
```

Staged rollout (10%, in progress):

```sh
./gofastlane android upload \
  -credentials service-account.json \
  -package com.example.app \
  -file app-release.aab \
  -track production \
  -status inProgress \
  -rollout 0.1
```

Dry-run without publishing:

```sh
./gofastlane android validate -credentials service-account.json -package com.example.app -file app-release.aab
```

Flags: `-credentials` (or `GOOGLE_APPLICATION_CREDENTIALS`), `-package`, `-file`,
`-track`, `-status` (`completed`/`inProgress`/`halted`/`draft`), `-rollout`,
`-update-priority`, `-release-notes LOCALE=TEXT` (repeatable),
`-release-notes-file` + `-release-notes-locale`, `-validate-only`.

## iOS / App Store Connect

Requires Xcode command-line tools installed (`xcodebuild`, `xcrun`), and an
App Store Connect API key (App Store Connect → Users and Access → Keys) —
username/app-specific-password auth is also supported but deprecated by
Apple.

Build + package + upload in one step:

```sh
./gofastlane ios release \
  -workspace MyApp.xcworkspace \
  -scheme MyApp \
  -archive-path build/MyApp.xcarchive \
  -export-options-plist ExportOptions.plist \
  -export-path build/export \
  -api-key-id ABC123XYZ \
  -api-issuer-id 11111111-2222-3333-4444-555555555555 \
  -api-key-path AuthKey_ABC123XYZ.p8
```

Or run each step independently:

```sh
./gofastlane ios archive -workspace MyApp.xcworkspace -scheme MyApp -archive-path build/MyApp.xcarchive
./gofastlane ios export -archive-path build/MyApp.xcarchive -export-options-plist ExportOptions.plist -export-path build/export
./gofastlane ios upload -ipa build/export/MyApp.ipa -api-key-id ABC123XYZ -api-issuer-id 11111111-... -api-key-path AuthKey_ABC123XYZ.p8
./gofastlane ios validate -ipa build/export/MyApp.ipa -api-key-id ABC123XYZ -api-issuer-id 11111111-... -api-key-path AuthKey_ABC123XYZ.p8
```

The API key is copied to `~/.appstoreconnect/private_keys/AuthKey_<id>.p8`
if not already present there, since that's where `altool` looks for it.

Legacy auth: `-username you@example.com -password app-specific-password`
instead of the `-api-*` flags.

## Layout

```
cmd/gofastlane/     CLI entrypoint and flag parsing
internal/android/   Play Store publishing (androidpublisher/v3)
internal/ios/        App Store building (xcodebuild) and publishing (altool)
internal/cliutil/    shared helpers for shelling out to external tools
```
