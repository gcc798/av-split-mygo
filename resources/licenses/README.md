# Bundled media tools

The application bundles FFmpeg 6.1.1 and FFprobe for offline media processing.
These are GPL builds; the FFmpeg and LAME license texts are included beside
this file. This notice records the binary provenance and checksums.

The checksums below identify the original executables under `resources/`.
MyGo signs the macOS app and its executable resources during packaging, so
the copies inside the `.app` bundles have different checksums after signing.

| Target | Build/source | SHA-256 (ffmpeg, then ffprobe) |
| --- | --- | --- |
| macOS arm64 | Built from FFmpeg 6.1.1 and LAME 3.100 source by `scripts/build-ffmpeg-darwin-arm64.sh`; `--enable-gpl`, no `--enable-nonfree`; static LAME. | `8fce0e296b43bb5dc5f3cb3805db814f4f9b873cb5797f7450577248eba9491e` / `48e635176b5810f2d4f9c199350608581f4867f444e8e1c5b1853309182d8e21` |
| macOS amd64 | `ffmpeg-static` b6.1.1 release, Evermeet build for macOS x64. | `ebdddc936f61e14049a2d4b549a412b8a40deeff6540e58a9f2a2da9e6b18894` / `fa3add0ce901f7241abe0dfc0155d958fc834aca3f8ce61f87cc712ae669c1e0` |
| Windows amd64 | `ffmpeg-static` b6.1.1 release, Gyan.dev 6.1.1 essentials build (GPLv3). | `04e1307997530f9cf2fe35cba2ca7e8875ca91da02f89d6c7243df819c94ad00` / `3a7e2dc003dc2cd1472827e4c7c4f056ae1ae0ae7c5bbc580c99b49827351ba4` |

Upstream references:

- FFmpeg source: <https://ffmpeg.org/releases/ffmpeg-6.1.1.tar.xz>
- LAME source: <https://sourceforge.net/projects/lame/files/lame/3.100/lame-3.100.tar.gz>
- `ffmpeg-static` release: <https://github.com/eugeneware/ffmpeg-static/releases/tag/b6.1.1>
- Gyan Windows build: <https://www.gyan.dev/ffmpeg/builds/>
- Evermeet macOS builds: <https://evermeet.cx/ffmpeg/>

The Intel macOS and Windows binaries are unmodified upstream builds. Preserve
their accompanying license notices when redistributing them. The exact source
corresponding to those two upstream builds must be provided as required by
their licenses. No root application license is selected by this notice.
