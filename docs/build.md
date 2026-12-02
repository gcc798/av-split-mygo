# 构建与发行

## 本地开发

```sh
go tool mygo doctor
go tool mygo dev
```

本机手动验收时，可通过 `AV_SPLIT_FFMPEG` 和 `AV_SPLIT_FFPROBE` 指定成对的可执行文件绝对路径。此开发覆盖只接受显式路径，不搜索 `PATH`。

MyGo 原生 UI 在 macOS 使用 Metal、Windows 使用 Direct3D 11，官方 desktop 构建默认 `CGO_ENABLED=0`，桌面版不依赖 WebView2。当前开发主机为 macOS Apple Silicon；Intel macOS 引擎通过 Rosetta 验证，Windows 包尚未在 Windows 实机启动。

## 发行构建

框架支持使用 MyGo CLI 指定目标平台，macOS APP Bundle 和 Windows GUI EXE 由 CLI 打包：

```sh
go tool mygo build -platform windows/amd64
go tool mygo build -platform darwin/amd64
go tool mygo build -platform darwin/arm64
```

三个目标平台的 FFmpeg/FFprobe 已放入 `resources/<goos>-<goarch>/`。MyGo 会将对应目录拷贝到应用资源区；应用从 MyGo 的资源路径解析配套二进制，不搜索系统 `PATH`。

使用 MyGo 生成三个目标平台的包：

```sh
go tool mygo build -platform darwin/arm64 -sign - -o dist
go tool mygo build -platform darwin/amd64 -sign - -o dist
go tool mygo build -platform windows/amd64 -skip-installer -o dist
```

Windows 绿色版输出在 `dist/windows-amd64/`：GUI EXE、`ffmpeg.exe`、`ffprobe.exe` 和 `licenses/` 同级，需保持这些文件相邻。macOS 输出在 `dist/darwin-<arch>/`，包含对应架构的 APP Bundle 与 DMG；`-sign -` 是本地 ad-hoc 签名，不等于面向消费者的 Developer ID 签名或公证。

源码交叉编译 `GOOS=windows/amd64`、`darwin/amd64`、`darwin/arm64` 已通过。打包后应检查目标平台引擎是否只被放入对应资源目录，并校验可执行文件哈希。

平台资源固定为 FFmpeg 6.1.1：Apple Silicon 从官方源码静态构建（外部编码器 LAME 3.100，无 nonfree 外部库）；Intel macOS 使用 `ffmpeg-static` b6.1.1 中的 Evermeet 静态构建；Windows x64 使用 `ffmpeg-static` b6.1.1 中的 Gyan GPLv3 essentials 构建。来源、哈希和许可证文本见 `resources/licenses/`。Apple Silicon 可使用 `scripts/build-ffmpeg-darwin-arm64.sh` 重建。

当前本地包已生成并通过包结构、macOS ad-hoc 签名与 DMG 校验；Apple Silicon 与 Intel 引擎构建已在本机通过（Intel 使用 Rosetta 验证）。Windows EXE 是 PE x64 GUI 程序，尚未在 Windows 实机启动验证。

这些包尚未完成消费者发行所需的 Developer ID 签名/公证，以及 Intel macOS/Windows 上游源码再分发核对。应用本身许可证尚未指定；发布前需选定与 GPL 组件兼容的许可证，并提供 GPL 要求的对应源码与构建材料。项目内存在 GPL 媒体工具不妨碍开发和构建，但不等同于已经满足发行义务。

未签名发行可能触发 Windows SmartScreen 和 macOS Gatekeeper。正式 macOS 分发应使用 Developer ID 签名并考虑公证；这些步骤和各平台实机验证尚未完成。
