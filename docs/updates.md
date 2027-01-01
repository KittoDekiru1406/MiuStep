# Desktop updates

MiuStep 0.12.3 and earlier need one manual upgrade. The first build with this feature is 0.13.0. Version 0.13.0 can check for the signed 0.14.0 preview. On Mac, install the downloaded DMG manually.

## For users

1. Open **Settings → General → Updates**. Choose **Check for updates**, or turn on **Check daily**. Automatic checks are off by default. Both include previews. An indicator in settings and a button on the home screen announce a new version.
2. Open **What’s new** to read the signed notes. Choose **Download update**. Cancel at any time during the transfer. The app checks the size and SHA-256 digest against a signed manifest. An invalid signature stops the update.
3. If **Update & restart** appears, confirm to quit the pet and install. A successful startup keeps your settings. On Linux, authorize the package transaction in the system dialog. If the new program fails its startup check, the helper attempts to restore the previous package and settings. Linux may require another authorization.
4. If you see **Show in folder**, follow the [manual steps](install.md#updates-and-rollback). This also applies to source builds, ad hoc Mac previews and systems without a recovery installer. If macOS blocks an unverified build, keep protections enabled. See [Apple's advice](https://support.apple.com/en-us/102445). A project signature cannot establish Apple notarization.

If installation is interrupted or recovery fails, quit the app and reinstall your last trusted package. The `updates` directory beside [settings.json](install.md) contains staging files. A failed restart can leave a `settings.backup` there. Back up your current preferences before restoring that file. Do not share this directory. Manual upgrades, power loss, disk failure, denied permissions and failures after the startup check are outside automatic recovery.

## Network and trust

The app works offline. A check requests the latest 30 public releases from the [GitHub releases API](https://docs.github.com/en/rest/releases/releases#list-releases). It compares numeric vMAJOR.MINOR.PATCH tags, including GitHub pre-releases. It skips drafts and never offers an equal or older version. GitHub receives normal request metadata including your IP address. Downloading a package identifies the installed build's OS and architecture. No pet, pointer, account, device identifier or preference data is sent.

A daily check runs while the app is open and persists its timestamp across restarts. Manual checks work independently. The app verifies an Ed25519 signature over the exact payload with a protocol prefix and an embedded project public key. It accepts only the expected version and platform filename. Notes are displayed as text. Installers are limited to 100 MiB each. A release without a valid manifest cannot be installed through this feature.

The updater never asks for passwords. Windows uses the per-user installer. Linux requires a managed installation in /usr/bin and a system authorization agent. Both fetch a second verified installer for the current version before offering a restart. The Mac helper requires a trusted installation in Applications, checks the replacement bundle, and stages a backup on the same volume. The app restores the pointer before quitting. The new process must report its version from the render loop within 20 seconds and stay up for two more seconds.

## For maintainers

Build the six installers using the [packaging instructions](../CONTRIBUTING.md#packages). Validate their version, origin and contents before signing. Store the private seed outside the repository with restricted permissions and an encrypted offline backup. Never put it in a release, CI log or Git history.

For a new independent fork only, run `go run ./cmd/miustep-sign init /private/path/update.key` once on a trusted Unix host. Set the printed public key in internal/update/key.go and change the repository in internal/update/client.go **before** building clients. Existing installations trust their original public key. Losing or replacing it requires a trusted manual upgrade.

For a normal release, use the existing key. Create a short plain text notes file of at most 8192 bytes. After any platform signing, run from the source root on the signing host.

```sh
go run -p 1 ./cmd/miustep-sign sign "$MIUSTEP_SIGNING_KEY" "$ASSETS" "$NOTES"
MIUSTEP_VERIFY_PACKAGES="$ASSETS" go test -p 1 -count=1 -run TestPublicPackages ./internal/update
```

Add MiuStep-update.json to the release assets. Include it when regenerating SHA256SUMS. Publish all assets together with the matching tag. Retain previous versions for recovery. Release approval is separate from signing.

To build for a registered Apple developer, configure a Developer ID Application identity and an existing notarytool keychain profile. Setting both options submits the DMG to Apple. Use them only for an authorized public build.

```sh
MIUSTEP_DEVELOPER_ID="Developer ID Application: …" MIUSTEP_NOTARY_PROFILE="miustep" ./packaging/mac.sh
```

With neither option set the build stays local and uses an ad hoc signature. See [Apple's notarization workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow). Verify the downloaded image on clean Mac accounts before claiming support.
