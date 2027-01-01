# Install and use MiuStep

[Home](../README.md) · [Development setup](../CONTRIBUTING.md) · [Verification status](release.md)

Download [MiuStep 0.14.0](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.14.0) and choose the DMG, EXE or DEB for your desktop under **Assets**. The source code archives are for developers. Start with the normal cursor visible. No account or network connection is required to run it.

## Check a package

Choose a file for your CPU. `amd64` means Intel or AMD x64. `arm64` means Apple Silicon or another 64-bit ARM processor. A Universal Mac package contains both architectures. Compare the full SHA-256 digest with the line for that exact filename in the same release's `SHA256SUMS`. Stop if it differs. A matching checksum detects a changed file. It does not establish the identity of the publisher.

| System | Example command in the download directory |
| --- | --- |
| macOS | `shasum -a 256 MiuStep-mac-universal.dmg` |
| Windows PowerShell | `Get-FileHash .\MiuStep-windows-amd64-setup.exe -Algorithm SHA256` |
| Linux | `sha256sum MiuStep-linux-arm64.deb` |

## macOS

Check **About This Mac** before downloading. The 0.14.0 Universal DMG targets macOS 13 and newer on Apple Silicon and Intel. Hardware verification is still pending on older releases.

1. Open the DMG. Drag **MiuStep** to **Applications**, eject the image and open the copy in Applications. For a source build, drag `dist/MiuStep.app` to Applications.
2. Use **Miu → Settings** in the menu bar to reopen the window. The app has no permanent Dock icon.
3. The preview DMG and local builds use ad hoc signatures. They lack Developer ID signing and notarization. If blocked, stop and build the reviewed source with Xcode Command Line Tools and Go. Leave system protections enabled.

To remove, turn off **Settings → General → Open at login**, select **Quit MiuStep**, then move the app to Trash. The DMG can be removed separately.

## Windows

Check **Settings → System → About → System type**. Choose amd64 for an x64 processor with 64-bit Windows or arm64 for Windows on Arm. Choose the 386 installer only for 32-bit Windows 10. Windows 11 targets x64 and ARM64.

If the pet follows a finger but does not react to taps or scrolling, check that Windows itself receives taps and two-finger scrolling. Verify the pet’s click and scroll reactions are on and reduced motion is off. The [device checklist](release.md#windows-touchpad-checks) covers 0.14.0.

The installers are unsigned test builds for the current account. Native Windows verification is pending. Leave security controls enabled. If you prefer to build, run these commands in PowerShell from the source root with Go installed.

```powershell
$env:GOMAXPROCS = '2'
go test -p 2 ./...
go build -p 2 -trimpath -buildvcs=false -ldflags="-H windowsgui" -o MiuStep.exe ./cmd/miustep
.\MiuStep.exe
```

For an installer build, use the matching `MiuStep-windows-<arch>-setup.exe`. Launch from Start, then use **Settings** in the notification area. The interface opens in the default browser. To remove, quit from the tray and select **MiuStep → Uninstall** under Windows Apps. The uninstaller asks whether to remove preferences. For a standalone executable, disable login startup, quit and remove only the executable.

## Linux

Use a composited X11 desktop with a web browser and ALSA playback. Check `echo "$XDG_SESSION_TYPE"`. Sessions reporting Wayland are unsupported, including GNOME and KDE Wayland sessions with XWayland. If the overlay cannot start, run `miustep` in a terminal for the reason.

Open a matching DEB in your software installer or run the following on Ubuntu for ARM64. Substitute `amd64` on x64.

```sh
sudo apt install ./MiuStep-linux-arm64.deb
miustep
```

Opening MiuStep again brings settings back in the browser. To remove, turn off **Open at login**, quit on the home screen and remove MiuStep in the software manager or run `sudo apt remove miustep`.

## Updates and rollback

1. From 0.12.3 or earlier, install 0.14.0 manually. From 0.13.0 onward, use **Settings → General → Updates** to check GitHub now or enable daily checks. Review the notes, download and confirm **Update & restart** when offered. For **Show in folder**, follow the manual steps below. See [verification and recovery](updates.md).
2. Turn off login startup if moving the app. Quit the running copy. Back up the settings file below if it exists. Keep the old package until you have checked the update.
3. Replace the app in Applications, rerun the Windows installer for the same account, or install the newer DEB. Preserve the previous path.
4. Launch once. Verify version, pet, shortcut and sound. Cursor replacement starts off. If the new version fails, quit and reinstall the previous package. Restore its settings backup while the app is closed.

## Cursor recovery

- Try **Control + Option + M** on macOS or **Ctrl + Alt + M** on Windows and X11. If there is a conflict, change M to J in **General** and test again. Keep the native pointer if the shortcut fails.
- In the 0.14.0 preview on Mac and X11, press **Esc** while settings has focus or choose **Restore pointer** in the header. This leaves the pet visible. In other apps, use the global shortcut above.
- If the marker lags, duplicates or disappears, use the shortcut, **Restore pointer** in Cursor settings, or **Quit MiuStep**. If unresponsive, end MiuStep from the OS process manager.
- The watchdog in experimental mode requests recovery on loss of the app heartbeat. Recovery after crashes, sleep and display changes still needs physical testing. Windows keeps the native pointer.

## Focus and performance

In **General → Focus**, enter a comma-separated list of exact names. Use the localized Mac app name (Keynote), the Windows executable name (obs64.exe) or the second X11 WM_CLASS field (Firefox). Case does not matter. Names containing commas cannot be matched. The list is saved locally in settings. Redact it before sharing a settings file. When rules are enabled, MiuStep checks the foreground application locally about twice a second. It retains neither foreground history nor window titles.

Full-screen detection depends on the active desktop and the window manager. An unavailable name or state may prevent matching. Use manual pause before a presentation. A manual pause takes precedence over an app rule. Timers last for the current session. After a pause, replacement stays off until you explicitly enable it again.

Start with **Motion → Performance → Auto power**. If the system does not report battery status, Auto power uses Smooth. To save CPU on external power, select Balanced or Battery saver. Reduce motion uses a static pose and overrides the mode. Open **General → Live performance** for at least one refresh interval. The figures cover MiuStep itself, including the local settings server. Browser, compositor and audio helper processes have separate costs. Resident memory includes shared pages. Position and pose counts measure submissions and drawing in the app. They cannot establish how often the monitor displayed a frame.

Move the pointer in a steady circle for a few seconds. **Frame work** measures simulation and rendering. **Active gap** measures time between updates sent to the OS, including moves that reuse a pose. A p95 of 17 ms means 95% of sampled intervals were 17 ms or shorter. A dash means there are too few intervals in the current sample (20 for p95, 100 for p99). Rest and resume break the series. Compare the same motion, screen and power source when changing modes.

## Local files and privacy

No account or analytics. Update checks are off by default. When requested, GitHub sees the network address, and the downloaded filename identifies the platform. A temporary server on 127.0.0.1 serves settings. Do not share its session URL. Browser history may persist on Windows and Linux. Close settings and quit on a shared machine. Hide the pet before sharing your screen.

| OS | Preferences | Optional login entry |
| --- | --- | --- |
| Mac | `~/Library/Application Support/MiuStep/settings.json` | `~/Library/LaunchAgents/local.miustep.desktop.plist` |
| Windows | `%APPDATA%\MiuStep\settings.json` | `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\MiuStep.cmd` |
| Linux | `~/.config/MiuStep/settings.json` | `~/.config/autostart/miustep.desktop` |

On Linux, substitute `$XDG_CONFIG_HOME` for `~/.config` when set. Prefer **General → Reset to defaults**. For a complete removal after quitting, remove only the MiuStep files above if they remain and you no longer want the settings. Version 0.14.0 uses an in-memory player on Mac and pipes audio to `aplay` on Linux.

## Common questions

**No sound?** Raise **Sound → App volume** above zero. Choose **Preview sounds**. This works even with automatic sounds off. Enable **Interaction sounds** to hear calls on waking, double-click and middle click. Storm uses the middle button for thunder. Check the output device and, on Linux, the availability of `aplay`.

**Settings disappeared?** Closing the window keeps the pet running. Use the menu, tray or launcher above. On Linux, a console launch with `-no-open` prints a private, temporary URL for the local browser.

**Found a bug?** Include the version, platform, architecture, display scale and a minimal reproduction. Redact personal data. Follow the [security policy](../SECURITY.md) for sensitive reports.
