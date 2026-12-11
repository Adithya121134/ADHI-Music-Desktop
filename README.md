# ADHI Music

**A desktop music player built for a focused, modern listening
experience.**

ADHI Music is a desktop music application with a dark visual identity,
music discovery, library navigation, queue management, and a dedicated
now-playing experience.

> **Intelligence. Without Boundaries.**

## Screenshots

### Home --- Music discovery

Browse song mixes and music collections from the home screen.

![ADHI Music home screen](docs/screenshots/adhi-music-home.png)

### Now Playing --- Playback and queue

View album artwork, playback controls, the upcoming queue, and the
Lyrics and Related tabs.

![ADHI Music now-playing
screen](docs/screenshots/adhi-music-now-playing.webp)

## Highlights

-   **Music discovery:** Home screen with song mixes and curated music
    collections.
-   **Now Playing:** Dedicated playback view with prominent album
    artwork and track information.
-   **Queue management:** View upcoming tracks and clear the queue.
-   **Lyrics panel:** A dedicated Lyrics tab alongside Up next and
    Related.
-   **Playback controls:** Play/pause, previous/next, shuffle, repeat,
    seek, and volume controls.
-   **Library navigation:** Access Home, Podcasts, Search, Discover,
    Library, Downloads, and Settings.
-   **Dark interface:** A dark desktop layout with a compact sidebar and
    floating playback dock.

*Feature descriptions above are based on the supplied application
screenshots. Availability and behavior may vary by build.*

## Technology

The project is built as a native Go desktop application using the MyGo
UI framework. The repository also includes supporting components for
media playback and online media resolution.

Known project technologies include:

-   Go
-   MyGo
-   FFmpeg
-   yt-dlp
-   Oto v3
-   Windows desktop integration

## Requirements

For a Windows development environment, install the tools required by the
project:

-   Go toolchain
-   MyGo CLI/tooling used by this repository
-   FFmpeg
-   yt-dlp
-   Git

Make sure `ffmpeg` and `yt-dlp` are available on your system `PATH` if
you intend to use the media features that depend on them.

## Getting the source

``` powershell
git clone https://github.com/Adithya121134/ADHI-Music-Desktop.git
cd ADHI-Music-Desktop
git checkout adhi-rebranding
```

## Build

The repository includes a compatibility script for generating the Go
modfile used by the project. From the repository root in PowerShell:

``` powershell
$modfile = powershell -ExecutionPolicy Bypass -File .\scripts\dux-go-modfile.ps1
$env:GOFLAGS = "-modfile=$modfile"
go build -ldflags="-H=windowsgui" -o "build\windows-amd64\ADHI Music.exe" .
```

Run the generated executable:

``` powershell
Start-Process ".\build\windows-amd64\ADHI Music.exe"
```

Build requirements and commands may change as the project evolves. Check
the repository scripts and workflow files for the current release
process.

## Repository

-   **GitHub:** https://github.com/Adithya121134/ADHI-Music-Desktop
-   **Development branch:** `adhi-rebranding`
-   **Upstream project:** https://github.com/EchoMusicApp/Desktop

This project is based on the Echo Music Desktop codebase. Retain and
review the repository's `LICENSE` and upstream attribution notices when
using or redistributing the code.

## Project status

The `adhi-rebranding` branch contains the ADHI Music rebranding and
desktop improvements. A successful Git push confirms that the source
changes are published; it does not, by itself, certify every feature,
installer, or build on every Windows machine.

## Contributing

1.  Fork the repository.
2.  Create a feature branch.
3.  Make a focused change and test it locally.
4.  Open a pull request with a clear description and verification notes.

## License

See the [`LICENSE`](LICENSE) file in this repository for the applicable
license and terms.
