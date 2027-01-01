# Changelog

[Download the 0.14.0 pre-release](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.14.0) for macOS, Windows or Linux X11. Versions before 0.12.2 were local builds.

## 0.14.0

Public pre-release. Use **Settings → General → Updates** in 0.13.0. Mac previews require manual installation.

- Reduce work per frame when using a translucent pet.
- Reuse eight full-resolution frames while the pet sleeps. Movement, clicks and scrolling still wake the pet immediately.
- Choose Auto power, Smooth, Balanced or Battery saver. Keep the pet moving with the pointer between poses and respond immediately to a sharp turn or a click.
- Pause for a set time, hide the pet in full screen or exclude selected apps. The system pointer stays on when the pet returns.
- Check CPU, memory, pose rate and the time between updates in General → Live performance.
- Adjust voice, tap and movement levels separately. Reuse the last four sounds at their selected volumes, play from memory on macOS and stream to aplay on Linux.
- Reduce drawing work without reducing image resolution. Send fewer unchanged samples to the animation engine while the pet sleeps on X11.
- Reuse the Windows overlay bitmap when only the position changes and handle queued mouse input in batches on 64-bit systems.

## 0.13.0

Public pre-release. Install manually if you use 0.12.3 or earlier.

- Give both cats rounder faces, closer ears and softer eye highlights. The Shorthair stretches its tail out when seated.
- Keep alternating steps at walking speed and bound in pairs at a run. Cats lift a paw, swat the click point and bounce back on release.
- Check for new releases on demand or opt in to daily checks. Show signed release notes and download the matching package after confirmation.
- Verify the release signature, version, size and SHA-256 before offering installation. Use the manual installer for ad hoc Mac previews or when safe recovery is unavailable.
- Add an update helper with startup checks and rollback, plus optional Developer ID signing and notarization for maintainers.

## 0.12.3

Public pre-release. Windows touchpad behavior still needs testing on physical devices.

- Restore the native pointer from any settings pane with Escape or the header button on Mac and X11. Repeated restore requests keep the pointer visible.
- Place the reaching paw and impact at the press location, including quick taps. Round the chest and belly and reduce ear height on both cats.
- Listen for short taps and vertical or horizontal scroll events delivered as mouse messages on Windows. Keep raw input and physical button state as fallbacks.
- Catch short button presses and both scroll axes on X11 with XInput2. Keep polling for held buttons and older servers.
- Use the Windows press location when a finger moves before the next frame. Keep following the live pointer during drags.
- Add a Windows 10 x86 build, correct the native tray structure size, restore the icon after Explorer restarts and use system scaling on early Windows 10 builds.
- Set and verify the macOS 13 deployment target on Apple Silicon and Intel. The previous DMG inherited macOS 26.5 from the build environment.

## 0.12.2

- Document first launch, manual updates, recovery, removal and platform limitations. Build Mac bundles in a clean staging directory and verify source exports against a reviewed manifest.
- Roll the axe wrist into contact. Add a charging arc, slash trail, overhead bolt, shock wave and a discharge between both weapons.
- Add distinct two-part cat calls, a battle cry and separate axe and hammer cues. Animal calls respond to a double-click or middle click and take priority over movement sounds.
- Name each preview after the selected character's sound and show weapon samples only for the hero.

## 0.12.1

- Give Storm a curved axe and a hammer. Preview the left, right and middle actions directly on the stage or from the home shortcuts.
- Open settings on an explicit Mac launch, including after an upgrade. Login launches still run quietly.
- Compress Mac disk images and offer separate Apple Silicon and Intel builds alongside the default Universal target.

## 0.12

- Drag the character or platform to inspect a still from any angle. The 960 px portrait replaces the automatic home loop. Paused angle changes request a single frame.
- Use the compass and the separate frame buttons in All motions. Walk cycles now phase the forelegs and roll toes into each step.
- Added Storm, an original armored character with two independent hammers and optional lightning. A sixth palette slot is appended to older settings.
- Added a dedicated manual audio player, a working Preview sounds button and new steps, sprint, shake and thunder cues.

## 0.11

- Resize the desktop pet from the main screen, inspect a large still and drag to rotate the camera around a pose.
- The showcase draws a full detail frame on selection, then plays a 640 px portrait with trimmed transparent margins.
- The neck, shoulder, tail and ear roots blend into the torso. Ear flicks, breathing, sniffing and tail movement respond to the pose.
- New synthesized voices and cushioned action sounds remain optional. Reduced motion reuses static artwork.
- General settings include offline update instructions. Existing profiles are read without rewriting them on launch.

## 0.10

- English is the default. Switch to Vietnamese in Settings → General.
- The motion viewer adds a joint overlay, eight directions, single-frame steps and high-resolution stills.
- Scroll rolls and shake falls use separate three-dimensional rotations. Small pets use more samples per pixel.
- Drag release has its own recoil. Optional sounds cover roll, drag and release.
- Desktop integration checks include a temporary GTK file transfer on X11.

## 0.9

- Introduced speed-dependent walking, sprinting, banking, braking and dragging.
- Added the Move & drag playback trace.

## 0.8

- Added click ripples, double taps and separate rest and wake motions.

## 0.7

- Updated all five pets with individual coats, eyes and facial details.
