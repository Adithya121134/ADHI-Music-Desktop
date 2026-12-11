# ADHI MUSIC — Release Validation & Functional Test Report

**Status**: **NOT READY FOR RELEASE** (Static compilation, metadata, and CI workflow verified; runtime test execution, NSIS installer generation, and live Windows launch remain blocked on this host by Windows Application Control / Smart App Control and must pass in GitHub Actions CI or a signed/permitted host).

---

## 1. Build Artifact Report

- **Target Artifact**: `E:\ADHI\Desktop\build\windows-amd64\ADHI Music.exe`
- **File Exists**: Yes (`41,453,056` bytes)
- **SHA-256**: `0ef344e4ba0d17a80b92ac83ea8d6a60887d9a9497d2998d9d9046c2294c71e5`
- **PE Header**:
  - Signature: `PE\0\0`
  - Machine: `0x8664` (`AMD64`)
  - Optional Header Magic: `0x020b` (`PE32+`, 64-bit)
  - Subsystem: `2` (`WINDOWS_GUI`, via `-ldflags=-H=windowsgui`)
  - Sections: `.text`, `.rdata`, `.data`, `.pdata`, `.xdata`, `.idata`, `.reloc`, `.symtab`
- **Go Build Metadata (`go version -m`)**:
  - Go toolchain: `go1.27.4` (`GOOS=windows`, `GOARCH=amd64`, `CGO_ENABLED=0`)
  - Key dependencies verified: `github.com/egoist/mygo v0.9.0`, `github.com/duxlabs-dev/dux-go` (replaced by `E:/ADHI/Desktop/.mygo/dux-go/module`), `github.com/ebitengine/oto/v3 v3.5.1`, `github.com/ebitengine/purego v0.11.3`, `github.com/Microsoft/go-winio v0.6.4`, `github.com/getsentry/sentry-go v0.50.0`, `github.com/fsnotify/fsnotify v1.10.1`.
- **Embedded Assets**:
  - `internal/app/splash.html` (`Intelligence. Without Boundaries.`) and `internal/fonts/GoogleSans.ttf` are embedded.
  - **`.rsrc` Section (`Has .rsrc: False`)**: Because `mygo.exe` is blocked by Windows Application Control on this host, `ADHI Music.exe` was compiled with `go build` rather than `go tool mygo build`. Consequently, `mygo_windows_amd64.syso` (icon, manifest, version resource) is **not** embedded in this local binary and will be embedded by `go tool mygo build -platform windows/amd64` in CI.

---

## 2. Test Compilation & Execution Report

Using `scripts/dux-go-modfile.ps1` (`-modfile=.mygo/dux-go/go.mod`):

| Category | Count | Details |
| --- | --- | --- |
| **Tests Compiled** | **29 / 29** | `internal/addonstream`, `app`, `applog`, `artwork`, `audio`, `cookies`, `credits`, `danklyrics`, `discordrpc`, `diskcache`, `extensions`, `ga4`, `history`, `keymap`, `lansync`, `lastfm`, `lru`, `lyrics`, `m3`, `mcpcontrol`, `offline`, `player`, `playstate`, `proc`, `report`, `secretfile`, `settings`, `systemmedia`, `youtube` (`0` compile failures) |
| **Tests Executed** | **0 / 29** | Blocked by Windows Application Control (`An Application Control policy has blocked this file`) |
| **Tests Passed** | **0 / 29** | Not executed locally; must run in `.github/workflows/adhi-windows.yml` |
| **Packages Without Tests** | **7** | root `main`, `internal/fonts`, `internal/fsutil`, `internal/memprof`, `internal/posthog`, `internal/sentry`, `internal/ytdlp` |

---

## 3. CI Runtime Verification Workflow

Updated `.github/workflows/adhi-windows.yml` targeting `windows-latest` on branch `adhi-rebranding`:
1. Checks out `adhi-rebranding`.
2. Installs Go (`go-version-file: go.mod` → `1.27.4`).
3. Installs `github.com/egoist/mygo/cmd/mygo@v0.9.0` and verifies `mygo version`.
4. Installs `nsis` and `ffmpeg` via Chocolatey and verifies `makensis /VERSION`.
5. Runs `scripts/dux-go-modfile.ps1` and ensures `resources/windows-amd64/{bin,licenses}` exist.
6. Runs `go test -v ./...`, saves `logs/test.log`, and stops the pipeline on failure.
7. Runs `go tool mygo build -o dist -platform windows/amd64` and saves `logs/build.log`.
8. Verifies PE signature, AMD64 machine (`0x8664`), GUI subsystem (`2`), `.rsrc` (`.syso` icon/manifest/version), and embedded splash assets (`logs/verify.log`).
9. Verifies `*-setup-*.exe` generation and performs silent NSIS install/uninstall verification (`logs/verify.log`).
10. Generates `dist/windows-amd64/SHA256SUMS.txt` and uploads executable, NSIS installer, and logs (`test.log`, `build.log`, `verify.log`).

- **GitHub Actions Run URL**: *Not yet triggered* (`origin` remote currently points to upstream `https://github.com/EchoMusicApp/Desktop.git` and `gh` CLI is not installed on this host).

---

## 7. Final Release Decision

**DECISION: NOT READY FOR RELEASE**

- **Evidence**:
  - Static compilation (`go build ./...`) and test compilation (`29 / 29` packages) passed.
  - Local `build/windows-amd64/ADHI Music.exe` (`41,453,056` bytes, SHA-256 `0ef344e4ba0d17a80b92ac83ea8d6a60887d9a9497d2998d9d9046c2294c71e5`) verified as valid AMD64 Windows GUI PE, but lacks `.rsrc` (`.syso`) because `mygo.exe` is blocked locally by Windows Application Control.
  - Runtime tests (`0 / 29` executed), NSIS installer (`adhi-music-setup-1.0.0-amd64.exe`), and live launch/playback checks (`0 / 10` executed) have **not** run yet.
- **Required to Approve Release**:
  1. Point a Git remote (e.g. `adhi`) to your ADHI GitHub repository and push `adhi-rebranding`.
  2. Run `.github/workflows/adhi-windows.yml` on `windows-latest` and confirm `test.log`, `build.log`, `verify.log`, and `SHA256SUMS.txt` pass.
  3. Execute the 10-point runtime verification on a permitted/signed Windows 11 host.

---

## 4. Installer & Metadata Validation

Verified in `mygo.json`, `assets/AppIcon.ico`, `internal/app/migrate.go`, and `internal/app/updates.go`:
- **Product Name**: `ADHI Music` (`slug: "adhi-music"`)
- **Version**: `1.0.0` (`versionCode: 100`)
- **Application Identifier**: `com.adhi.music.desktop`
- **Icon**: `assets/AppIcon.ico` (multi-size 16–256px) and `assets/icon.png` (1024x1024)
- **NSIS Installer Targets** (generated by `mygo build -platform windows/amd64` in CI): `adhi-music-setup-1.0.0-amd64.exe` (installs under user/program directory, Start Menu shortcut, Windows Uninstall registry entry). *Not yet generated locally due to `mygo.exe` Application Control block.*
- **Data Migration**: `migrateLegacyUserData` copies missing files from legacy Echo Music directories without deleting or overwriting existing files.
- **Updater Endpoints**: `EchoMusicApp/Desktop` and `desktop.echomusic.fun/update` removed from `mygo.json` and `internal/app/updates.go`.

---

## 5. Functional Test Plan (Executable in CI / Permitted Windows Host)

| # | Area | Verification Steps | Expected Result |
| --- | --- | --- | --- |
| 1 | **Application Startup** | Launch `ADHI Music.exe` | Window opens titled `ADHI Music` with Obsidian/Gold theme and no crash dialog. |
| 2 | **Splash Animation & Fallback** | Observe first 1.8s of launch (online & offline) | Three.js 3D golden `A` renders smoothly; offline mode falls back to 2D canvas; WebView disposes after 1.8s. |
| 3 | **Liquid Glass UI** | Inspect main window, sheet, and playerbar | Translucent Acrylic backdrop + `#080808`/`#121212` surfaces with `#D4AF37`/`#B8B8B8` rims. |
| 4 | **Search** | Press `Ctrl+K`, query a track/artist | Results load from YouTube Music; tracks are selectable. |
| 5 | **Music Playback** | Click any track | Audio streams via `yt-dlp` + `ffmpeg` + `oto/v3`; progress scrubber advances. |
| 6 | **Pause & Resume** | Toggle Space / Play-Pause button | Audio pauses/resumes immediately; system media controls update. |
| 7 | **Playlist Management** | Create/open playlist, add/remove/sort tracks | Changes persist and reflect in Library. |
| 8 | **Lyrics Synchronization** | Open Now Playing / Full-screen lyrics | Synced lyrics highlight and click-to-seek works. |
| 9 | **Equalizer** | Open Settings → Audio → 10-Band EQ | Preset and band gain changes alter playback audio in real time. |
| 10 | **Downloads & Offline Cache** | Download a track; check cache dir | Track plays offline; cache respects `ADHI Music Audio Cache`. |
| 11 | **Echo Connect Compatibility** | Enable LAN Sync on same Wi-Fi as Echo Android | `_echomusic._tcp.local.` discovers peer; 6-digit pairing & handoff succeed. |
| 12 | **Discord Rich Presence** | Enable in Settings while playing | Discord shows track, artist, and elapsed timestamp. |
| 13 | **Settings Persistence** | Change volume/theme/EQ, restart app | Settings reload identically from `settings.json`. |
| 14 | **User Data Migration** | Place sample `settings.json`/`history.json` in `%AppData%\Echo Music`, clear ADHI dir, launch | Missing files copy to ADHI dir; existing ADHI files and legacy source files remain untouched. |
| 15 | **Crash Recovery** | Trigger panic handler (`TestAPanicInBackgroundWorkShowsTheCrashDialog`) | Dialog displays `"ADHI Music hit a problem"` with scrubbed details. |

---

## 6. Known Limitations & Remaining Issues

1. **Local Execution Blocked by Windows Application Control**: Unsigned local binaries (`mygo.exe`, `*.test.exe`, `ADHI Music.exe`) cannot run on this machine without code signing or running in GitHub Actions CI.
2. **PE `.rsrc` & NSIS Installer Pending CI Run**: Running `.github/workflows/adhi-windows.yml` on `windows-latest` is required to execute `go test ./...`, embed `.syso` icon/version resources via `go tool mygo build`, and produce `adhi-music-setup-1.0.0-amd64.exe`.
3. **Minimal Bundled Tools**: `resources/windows-amd64/` currently uses minimal placeholders; full release builds require `ffmpeg.exe`, `yt-dlp.exe`, and `qjs.exe` (or having them on `PATH`).
