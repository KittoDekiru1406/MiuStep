# Release checklist

[Install](install.md) · [Contribute](../CONTRIBUTING.md) · [Security](../SECURITY.md) · [Test log](testing.md)

## 0.14.0 preview

[Download 0.14.0](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.14.0). This release adds power modes, focus rules, live performance measurements and separate audio levels. Use the device matrix below to check the first interaction after sleep and the return to the system pointer when focus rules activate. Keep 0.13.0 available for rollback.

## 0.13.0 preview

[Public pre-release](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.13.0) with six installers and a [signed update manifest](updates.md). The hardware checks below still apply. Keep [0.12.3](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.12.3) available for manual rollback.

Test a real upgrade from 0.13.0 to a newer signed version on each desktop before describing automatic installation as supported. Include authorization refusal, unexpected exit, interrupted downloads, a corrupt package, a failed restart, recovery, and preservation of preferences. Continue the physical checks below.

## 0.12.3 preview

[Public pre-release](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.12.3). Validate each row independently. Compilation does not confirm device behavior.

| Desktop | Build target | Physical checks still required |
| --- | --- | --- |
| macOS 13 Ventura | Universal, timer fallback | Intel and Apple Silicon, click at edges, scroll, sleep and resume |
| macOS 14, 15, 26 and later | Universal, display link with timer fallback | Both architectures where available, multiple displays, trackpad and pointer recovery |
| Windows 10 | x86 (386), x64, ARM64 | Native setup, tray, DPI fallback, touchpad and mouse on each architecture |
| Windows 11 | x64 and ARM64 | Native setup, tray, mixed DPI, Precision Touchpad and mouse on both architectures |
| Ubuntu X11 | x64 and ARM64 | Retest the changed paw geometry on a composited desktop |

### Virtual X11 checks

On Ubuntu 24.04 ARM64, run `MIU_TEST_FILES=1 tests/x11.sh` after installing the DEB. Repeat after upgrading from 0.12.2. The test starts a private Xvfb display. It checks complete button and wheel gestures between samples, marker position, click-through, text selection, file drag and pane resizing. It checks two consecutive restore requests and verifies that the cursor guard exits after a manual restore, pause, stall, crash or compositor loss. It cannot verify the visibility of the physical pointer. Test both CPU architectures on real desktops with a mouse and touchpad before claiming hardware support.

### Wayland assessment

The X11 package declines to start if the session type is Wayland or a Wayland display is set, even with a working X display. The Xvfb fixture varies those two signals independently. Setting a desktop name in a test does not run that desktop.

| Session | Integration to evaluate | Required before enabling |
| --- | --- | --- |
| KDE Plasma | The [KWin scripting API](https://develop.kde.org/docs/plasma/kwin/api/) exposes `cursorPos` and `cursorPosChanged`. A KWin component would need a separate drawing path. | Test fractional scaling, screen edges, missed short presses, full-screen effects, compositor restart and effect removal. Keep the real pointer visible. |
| GNOME | [Shell.Global.get_pointer](https://gnome.pages.gitlab.gnome.org/gnome-shell/shell/method.Global.get_pointer.html) could supply position inside an opt-in Shell extension. Sampling alone can miss quick taps. | Test overview, lock and unlock, scaling, input pass-through and [extension cleanup](https://gjs.guide/extensions/review-guidelines/review-guidelines.html) on disable. Destroy the overlay and disconnect handlers. Keep the real pointer visible. |

Neither integration ships in the DEB. The application never asks for access to raw input devices on Linux.

### Windows touchpad checks

Use a separate test account on each Windows version. Record the Windows build, CPU type, display scale, touchpad model and enabled tap gestures. Start with the regular pointer, click and roll reactions enabled and reduced motion off. Use a scrollable page outside the settings window.

1. Move one finger slowly and then quickly. The pet should walk and run. Tap once, then tap with two fingers for a context menu. Check the left and right paws respectively. Repeat a very quick tap between frames. Check for a single response.
2. Scroll slowly and quickly with two fingers in both axes. Confirm that Windows still scrolls the page and that the pet rolls. A gesture handled privately by an application may produce no mouse wheel message.
3. Hold and drag a disposable file, then release. Check the drop location. Repeat with an external mouse. Click at all four corners and at a display boundary.
4. Tap and immediately move the pointer a short distance. Check that the first paw strike stays at the tap. Repeat on a monitor to the left of the primary display. Test 100%, 125%, 150% and 200%. Confirm the tray icon is available after Explorer recreates the taskbar in a test session.
5. Pause and resume with Ctrl + Alt + M. A paused tap must not replay. Quit from the tray, relaunch, then uninstall. Never disable security tools to enable an input observer.

On a Windows development host, run `go test -p 1 ./cmd/miustep -run 'TestWindows|TestTouchpad' -count=1` in an interactive desktop session. This checks event translation, native structure sizes and observer startup and shutdown. A hardware pass requires the manual steps above.

To isolate touchpad delivery on Windows 10 or 11, quit MiuStep, open a scrollable page and run this optional test in PowerShell from the source root. Use only the touchpad for the next 20 seconds once the prompt appears. Scroll, tap once and tap with two fingers. Do not click with another device during the check.

```powershell
$env:MIUSTEP_TEST_TOUCHPAD = '1'
try {
    go test -p 1 -v -count=1 -run '^TestWindowsTouchpadDevice$' ./cmd/miustep
} finally {
    Remove-Item Env:MIUSTEP_TEST_TOUCHPAD
}
```

The check reports only whether left, right and scroll messages reached the observer. It does not identify devices, log pointer coordinates or send artificial input. If one is missing, check Windows gesture settings and repeat in a different app. If all three arrive, check the animation settings and repeat the desktop steps with MiuStep running. A successful probe alone cannot verify the animation, raw input fallback or scroll axis.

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
