# Release checklist

[Install](install.md) · [Contribute](../CONTRIBUTING.md) · [Security](../SECURITY.md) · [Test log](testing.md)

## 0.12.2 preview

**Scope** — [Desktop pre-release](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.12.2) with a Universal DMG and x64 and ARM64 installers for Windows and Linux X11. Keep the system pointer visible for everyday use. A stable desktop release still needs platform testing. The Mac build uses an ad hoc signature. Windows builds are unsigned.

| Area | Evidence | Before a stable release |
| --- | --- | --- |
| Artwork and motion | Six characters, rotation, contact, playback and pose tests. Synthetic footage and frame inspection. | Inspect real cursor sizes over text, pictures and dark or bright surfaces. Check fast turns at 60 and 120 Hz. |
| Audio | Generated PCM, mute and priority tests. Browser checks for nonzero playback samples. | Listen on built-in speakers and headphones. Test rapid clicking, device changes and missing output. |
| Preferences and accessibility | English and Vietnamese, small windows, dark mode, motion controls and keyboard frame stepping. | Test screen readers, keyboard-only setup, contrast and reduced transparency on each desktop. |
| macOS Apple Silicon | Local application and WebKit window exercised. Chrome tests use temporary preferences. | Repeat installation, upgrade, recovery and uninstall with the final distributed DMG on a second account. |
| macOS Intel | Universal binary assembled on Apple Silicon. | Run on Intel hardware. |
| Windows 10 and 11 | x64 and ARM64 build targets. Cursor replacement disabled. | Run setup, tray, shortcuts, upgrade and uninstall for each supported CPU and OS. |
| Linux X11 | Virtual Ubuntu ARM64 display exercises marker alignment, drag and watchdog. amd64 requires native verification. | Test both CPU targets on composited desktops. Check loss of compositor and display reconfiguration. |
| GNOME and KDE Wayland | Startup is rejected. | Keep unsupported until each native session is separately implemented and tested. |
| Performance | Short CPU, memory and render profiles are in the [test log](testing.md). | Record long-session CPU, memory including browser processes, battery use, frame p95 and input latency during activity and rest. |

### Run the desktop checks

Test each advertised platform with a disposable account. Record the build digest, OS version, architecture, display scale, refresh rate, result and open defects. A cross-build covers compilation. A virtual display covers only the interactions exercised in that fixture.

1. Install from the final file. Start offline. Change the pet, size, language and shortcut. Quit and relaunch. Verify a second launch opens settings without creating another pet. Test upgrade with settings preserved and rollback from backup.
2. Check click, text selection, context menus, drag and drop, scroll and resize near every display edge. Mix DPI scales, negative monitor coordinates and full-screen apps. Ensure other windows retain focus.
3. Verify the recovery shortcut before replacement. Exercise pause, quit, crash, stalled app and helper, lock, suspend, space change, hotplug and permission loss. **Block replacement on any target where the original pointer does not reliably return.**
4. Turn login startup on and off in the test account. Remove the package, sign in again and confirm there is no running process, unwanted login entry or cursor change. Check that retained data matches the user's choice.

### Prepare source and packages

Use a dedicated clean checkout. Keep local working history and private variants separate. Do not publish a whole build directory.

1. Review the change log, [asset rights](assets.md), license, notices and every path in `packaging/source-files.txt`. Review changes to the manifest as carefully as source changes. Check author identities and history before the first push.
2. Run `make verify` and `python3 packaging/verify.py --public` in the public checkout. Confirm the working tree is clean. Run `make race` on a supported host. The manual **Desktop checks** workflow has read-only permissions and no upload step.
3. Extract `dist/MiuStep-source.zip` into a new directory. Run `make verify` inside its MiuStep folder. Compare the regenerated ZIP byte for byte using the same toolchain. Check scripts retain execute permission.
4. Build from the extraction using the [packaging commands](../CONTRIBUTING.md#packages). Inspect installer contents and metadata, including executables, resources and examples. Watch for absolute paths, credentials, personal identifiers, unlicensed material or stale output.
5. Put only approved artifacts in an empty staging directory. Include LICENSE and NOTICE. Generate checksums after the last file change. On Mac run `shasum -a 256 MiuStep* LICENSE NOTICE > SHA256SUMS` then `shasum -a 256 -c SHA256SUMS`. On Linux use `sha256sum` instead of `shasum -a 256`.

### Publish and verify

Confirm the destination and private security reporting channel before publication. Review CI permissions and costs. Tag the exact reviewed public commit. Mark test builds as pre-releases, list unsupported platforms and distinguish unsigned packages. Publish only files that passed the intended checks. Download each posted file into a clean directory and verify its size and digest. Follow the installation instructions from the public page. Record the release URL and test results.

If a critical issue appears, withdraw affected downloads, post recovery steps and ship a corrected version under a new tag. Preserve prior checksums. Follow the [private reporting procedure](../SECURITY.md) for sensitive findings.
