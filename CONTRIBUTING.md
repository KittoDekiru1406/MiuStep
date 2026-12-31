# Contributing to MiuStep

Start with one reproducible issue. Describe the expected behavior, the smallest change that fixes it and the platforms you can test. Keep unrelated cleanup separate. New work must be redistributable under the MIT license. Document third-party rights in NOTICE and leave private references out of the repository.

## Requirements

Use Go 1.22 or later. The runtime uses the Go standard library and native desktop APIs. There is no frontend build step.

| Target | Development dependencies |
| --- | --- |
| macOS | Xcode Command Line Tools. Both architectures are built by `./build-mac.sh`. |
| Ubuntu X11 | gcc, libc6-dev, libx11-dev, libxext-dev, libxrender-dev, libxi-dev, libxfixes-dev, dpkg-dev. Use a compositor, xdg-utils and alsa-utils for runtime tests. |
| Windows | Go with Windows x86, x64 and ARM64 targets. Packaging needs NSIS and a POSIX shell. |
| Optional | FFmpeg and ffprobe for demos. Python 3.9+ for the source archive. |

### First checkout

Fork the public repository and clone your fork, or unpack the reviewed source ZIP for local experiments. Open the directory containing `go.mod`. Create a topic branch for a pull request. On Windows use the [PowerShell instructions](docs/install.md#windows). On Ubuntu, install the native headers before running Go commands.

```sh
sudo apt install build-essential libx11-dev libxext-dev libxrender-dev libxi-dev libxfixes-dev dpkg-dev xdg-utils alsa-utils
```

Run from a local user account. Quit other copies of MiuStep before testing. A second launch can reopen an existing instance. Avoid enabling login startup from a temporary build.

## Find the right layer

| Location | Change here |
| --- | --- |
| `cmd/miustep/` | Entry point, native event loops, cursor watchdog and local settings service |
| `internal/animation/` | Input, motion, 3D geometry, rasterization and preview sheets |
| `internal/audio/` | Original PCM effects, playback lifecycle and rate limits |
| `internal/config/` | Preference validation, atomic writes and login integration |
| `internal/ui/` | Embedded HTML, styles, shared helpers, motion viewer, settings and Vietnamese dictionary |
| `tests/` | Browser and desktop integration checks. Go tests live beside the implementation. |
| `packaging/` | Platform packages and the source archive allowlist |

A new pet needs a stable ID, an appended coat slot, geometry, UI and native menu entries. Never reorder saved slots. For a motion, exercise both the live animator and the viewer. Keep joint overlays tied to rendered geometry. When changing English copy, update `internal/ui/vi.json`, including accessible labels.

## Check a change

```sh
export GOMAXPROCS=2
go test -p 2 ./...
go vet -p 2 ./...
go test -race -p 2 ./...   # on a supported host with a C compiler
go run -p 2 ./cmd/miustep -duration 10s
```

Run `gofmt` on changed Go files. `make check` runs tests and vet. `make build` writes `dist/miustep`. `make verify` also generates the source ZIP, checks included links and verifies version fields. For a new file, add its relative path to the sorted list in `packaging/source-files.txt`. Run `python3 packaging/verify.py --public` after staging in a public checkout. This compares the Git index with the source manifest.

For visual changes, use `./demo.sh` to generate the four clips and refresh the pose sheet. Use synthetic paths for examples. Inspect small and large sizes, both themes, reduced motion and keyboard navigation. Input changes need tests for text selection, drag and drop, scroll, screen edges and the recovery shortcut. Keep the system pointer visible on new platforms until independent recovery works.

**Mac UI checks** use an isolated user profile and installed Chrome. Install Playwright Core locally outside the source tree.

```sh
./build-mac.sh
npm install --prefix dist/ui-test --ignore-scripts --no-audit --no-fund playwright-core@1.66.1
NODE_PATH="$PWD/dist/ui-test/node_modules" node tests/studio-mac.cjs
```

**Linux integration** requires Xvfb, xcompmgr, xdotool and x11-utils. The optional GTK file transfer, text selection and pane resize checks also need python3-gi and gir1.2-gtk-3.0. All generated input and recovery checks run on a private virtual display.

```sh
make build
MIU_TEST_FILES=1 tests/x11.sh "$PWD/dist/miustep"
```

## Packages

Use a clean extraction for distribution. Build one package at a time. `dist/` is disposable build output. Never edit the generated bundle in place.

| Host and tools | Command | Output in dist |
| --- | --- | --- |
| macOS, Go and Xcode tools | `./build-mac.sh` | `MiuStep.app` |
| macOS, same tools | `./packaging/mac.sh` | `MiuStep-mac-universal.dmg` |
| Apple Silicon package | `MIUSTEP_ARCH=arm64 ./packaging/mac.sh` | `MiuStep-mac-arm64.dmg` |
| Intel Mac package | `MIUSTEP_ARCH=amd64 ./packaging/mac.sh` | `MiuStep-mac-amd64.dmg` |
| Ubuntu with dpkg-dev | `./packaging/linux.sh` | `MiuStep-linux-<arch>.deb` |
| POSIX shell with NSIS | `./packaging/windows.sh` | `MiuStep-windows-<arch>-setup.exe` for x64, ARM64 and x86 (386) |
| Python 3.9+ | `python3 packaging/source.py` | `MiuStep-source.zip` |

Cross-building Linux requires a target C compiler and matching X11 libraries. For example, on an ARM64 host with the amd64 sysroot installed run `CROSS_CC=x86_64-linux-gnu-gcc ./packaging/linux.sh amd64`. A compiler pass alone cannot verify desktop behavior.

## Open a pull request

Include a focused regression test, relevant screenshots from the preview, commands run, OS, architecture, display scale and any untested cases. Distinguish cross-builds, virtual desktops and physical machines. Remove identifying details and never post settings links, private files, keyboard input or real pointer traces. Follow [SECURITY.md](SECURITY.md) for sensitive reports.

Maintainers can start **Desktop checks** manually. The workflow has read-only repository access and no publishing step. Follow the [release checklist](docs/release.md) before distributing a package.
