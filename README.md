# MiuStep

[Tiếng Việt](README.vi.md) · [Installation](docs/install.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Changelog](CHANGELOG.md)

A little desktop companion that walks, runs, rolls and naps beside your pointer. Pick a Japanese Bobtail, Domestic Shorthair, Golden Retriever, Shiba Inu, rabbit or Storm. One character follows you at a time. MiuStep remembers each one's colors.

**0.14.0 · Pre-release** · Free and [MIT licensed](LICENSE). No account, tracking service or subscription. The system pointer stays visible by default. Sound and launch at login are opt-in.

New in 0.14.0 · Choose how often your pet redraws, pause it during a meeting or hide it in selected apps. Adjust voices, clicks and movement sounds separately.

**Upgrading from [0.12.3](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.12.3) or earlier?** Quit the app and install this release manually. From 0.13.0 onward, use **Settings → General → Updates** to check for [signed updates](docs/updates.md). Daily checks are optional. Downloads require confirmation.

## Download 0.14.0 · Pre-release

The Universal DMG targets macOS 13 and later. Windows touchpad reactions depend on the mouse events delivered by Windows and still need [testing on physical devices](docs/release.md).

| macOS | Windows 10/11 | Ubuntu / Debian · X11 |
| :---: | :---: | :---: |
| **[Universal DMG](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-mac-universal.dmg)** | **[x64 EXE](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-windows-amd64-setup.exe)** · **[ARM64 EXE](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-windows-arm64-setup.exe)** · **[x86 EXE (Windows 10)](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-windows-386-setup.exe)** | **[x64 DEB](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-linux-amd64.deb)** · **[ARM64 DEB](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-linux-arm64.deb)** |

Mac users can use the same DMG on Apple Silicon and Intel. For Windows or Linux, choose **x64** for Intel or AMD, **ARM64** for Arm. Use **x86** only for 32-bit Windows 10. Quit any running copy first. On Mac, drag MiuStep to Applications. On Windows, run Setup. On Ubuntu, open the DEB in the software installer.

**Before installing** — macOS builds are signed ad hoc and lack notarization. Windows installers are unsigned. Leave system protections enabled. We tested the app on Apple Silicon and virtual Ubuntu ARM64 X11. Windows, Intel Mac and Linux x64 still need desktop testing. Wayland is unsupported.

[Release notes](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.14.0) · [SHA-256 checksums](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/SHA256SUMS) · [Install, update or remove](docs/install.md)

![MiuStep home screen with a calico Japanese Bobtail, size slider, rotation controls and six actions](docs/home.png)

## Run from source

Build from the source tree with Go 1.22+ and the [platform prerequisites](CONTRIBUTING.md#requirements).

| Desktop | What has been tested | How to start |
| --- | --- | --- |
| macOS | Apple Silicon locally. Intel cross-built only. Ad hoc signature, no notarization. | Run `./build-mac.sh`, then open `dist/MiuStep.app`. |
| Windows 10/11 | Cross-built x64, ARM64 and Windows 10 x86. System cursor stays visible. | In PowerShell, run `go run -p 2 ./cmd/miustep`. |
| Linux | Virtual Ubuntu X11 on ARM64, plus an emulated x64 executable. Wayland is unsupported. | From a composited X11 session, run `go run -p 2 ./cmd/miustep`. |

**First run.** Quit any previous copy. To try the pet for ten seconds without opening settings, run `go run -p 2 ./cmd/miustep -duration 10s`. For regular use, install to a permanent location before enabling **Open at login**. The interface starts in English. Switch languages in **Settings → General → Language**.

**Hide or quit.** Press **Control + Option + M** on Mac or **Ctrl + Alt + M** elsewhere to hide the pet and restore the pointer. Press again to show it. Use J if you changed the shortcut. Closing settings leaves the pet running. Reopen from the Mac menu bar, Windows tray or Linux launcher. Select **Quit MiuStep** on the home screen to stop it.

> **Experimental cursor replacement** is limited to macOS and X11. Test the shortcut first. The marker indicates the click point but cannot show the text caret or resize direction. For precise work keep the system cursor. [Recovery and known limitations](docs/install.md#cursor-recovery).

## Try the controls

- **Change the desktop pet.** Use the Pet size slider or − and + on the main screen. The preview switches to actual size while resizing. Choose Enlarge to return to the showcase. The corner expand button opens a large inspection view without changing the desktop pet.
- **Look around.** Drag the preview horizontally, or focus it and use the left and right arrows. Home or Reset view returns to the original camera. Drag directly on the yellow platform for a full 360° view. Release to keep the chosen angle. Escape closes the enlarged view. During a cursor replacement trial, the first Escape in settings restores the system pointer.
- **Move slowly, sprint and stop.** Watch the shoulders, spine and paws respond to speed. Dragging uses the same grip for files, text and windows. The pet reacts to release even if the destination rejects the drop.
- **Click, scroll or shake.** Left and right clicks trigger different paws. The middle button uses both. Choose **Pets → Heroes → Storm** for an axe, a hammer and lightning. Turn off impact effects to hide the lightning. Scrolling starts a roll. A strong shake triggers a spin and fall.
- **Inspect a motion.** In **All motions**, choose **Scroll**, turn on **Show bones** and try the eight directions. Pause or step to inspect a higher-resolution frame. The eight arrows also change the camera during **Move & drag**. Use the two outer arrows to step one frame.
- **Try sounds.** Click **Settings → Sound → Preview sounds** for the character cue or pick an individual effect. Raise the app volume above zero first. Enable **Interaction sounds** for clicks, sleep and waking. Double-click or use the middle button to call your animal. Both cats have two-part calls. Storm uses the middle button for a combined thunder strike and gives a battle cry on waking. Try **All motions → Call** with sound enabled. The second switch adds steps, sprint, shake, roll, drag and release. Repeated sounds are rate-limited. **Mute now** stops playback.
- **Reduce motion.** The Motion tab lets you disable individual reactions or reduce them together.

![Six characters sitting, moving, tapping, rolling, falling and sleeping](docs/poses.png)

## Power, focus and sound

- **Motion → Performance** selects Smooth on external power and Balanced on battery by default. Choose Balanced or Battery saver to limit new poses to 60 or 30 per second during steady movement. The pointer and contact marker keep their own clock. Clicks and sudden turns can briefly exceed the pose limit.
- **General → Focus** hides the pet for 15, 30 or 60 minutes. Select Resume to return early. Full-screen detection and local app exceptions are optional. Check [how matching works](docs/install.md#focus-and-performance) before sharing a screen.
- **General → Live performance** shows process CPU, resident memory, animation work and intervals between updates sent to the OS. **Sound → Sound mix** adjusts calls, taps and movement separately. On Mac and X11, **Larger click marker** enlarges the target around the same click point.

## Privacy and development

The app renders locally. It reads current pointer activity without storing movement history. The settings interface connects to a temporary loopback server. Keep its URL private. [Local files and privacy](docs/install.md#local-files-and-privacy) · [Report an issue safely](SECURITY.md)

- [Build, test and contribute](CONTRIBUTING.md) · [Project architecture in Vietnamese](docs/architecture.md)
- [Release checklist and testing matrix](docs/release.md) · [Detailed test notes in Vietnamese](docs/testing.md)
- [Asset inventory](docs/assets.md) · [Runtime notices](NOTICE) · [License](LICENSE)
