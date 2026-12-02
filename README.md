# 音视频分离助手

`av-split-mygo` 是使用 Go 和 MyGo 原生 UI 的独立桌面应用工程。它与同级目录中的 `av-split`（Wails 版本）互不关联。

当前阶段：macOS ARM64/AMD64 `.app` 与 DMG，以及 Windows AMD64 绿色版均已构建；包内 FFmpeg/FFprobe 已按目标平台放置。Windows 产物尚未在 Windows 实机启动验证，消费者发行签名/公证及完整源码发布准备仍待完成。

## 技术

- Go 1.27.4
- MyGo v0.10.0，纯 Go 原生 UI（无 WebView、CGO、Node.js 或 npm）
- 目标桌面平台：Windows AMD64、macOS AMD64、macOS ARM64

MyGo 官方资料：<https://github.com/egoist/mygo>。本工程按官方 `v0.10.0` 原生模板初始化，依赖版本固定于 `go.mod`。

## 开发

```sh
go tool mygo doctor
go tool mygo dev
```

本机测试可在启动开发程序时设置 `AV_SPLIT_FFMPEG` 与 `AV_SPLIT_FFPROBE` 为两个可执行文件的绝对路径；正式应用仍要求在应用资源目录提供配套引擎。

开发机需要 Go 1.27.3 或更新版本。Go 会按 `go.mod` 自动选择兼容 toolchain。原生 UI 使用 macOS Metal 或 Windows Direct3D 11；MyGo 桌面版无需 CGO。项目不使用 WebView。

## 状态与计划

参阅 [docs/development-plan.md](docs/development-plan.md)、[docs/build.md](docs/build.md) 与 [resources/licenses/README.md](resources/licenses/README.md)。随附媒体引擎采用 GPL 构建，应用正式发布前仍需选择项目许可证并按 GPL 履行源码提供义务；本机 Homebrew FFmpeg 不用于发行。
