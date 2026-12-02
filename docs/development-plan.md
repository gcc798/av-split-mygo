# 开发计划

## 产品范围

单个本地视频输入；独立选择视频容器（MP4、MOV、MKV、AVI）和音频格式（MP3、WAV、M4A、AAC、FLAC）；输出源目录或指定目录。当前不实现批处理、编辑、账号、网络服务或数据库。

## 技术决策

- MyGo 官方原生 UI：`github.com/egoist/mygo v0.10.0`。于 2026-12-01 对照官方 `v0.10.0` 文档、源码及 `examples/counter-native`、`examples/native`、`examples/frameless`。该版本要求 Go 1.27.3+；官方 CLI 已为本机选择 Go 1.27.4。
- 原生绘制使用 `ui.Box.Draw`、`ui.Path.CubeTo`、`Dash`；文件/目录选择使用 `mygo.Dialog.Open`；文件拖放使用 `Window.OnFileDrop`；后台结果回 UI 使用 `Window.Update`。
- 标题栏使用 `TitleBarHidden`，保留系统窗口控件与可缩放窗口边缘，标题内容通过 `ui.Context.TitleBar` 和 `DragWindow` 构建。
- 核心业务不依赖 MyGo；FFmpeg/FFprobe 需作为独立、可许可再分发的本地资源，不调用系统 PATH 作为正式发行回退。
- 项目内联系 QQ 为待替换占位值 `XXXXXXXXX`，集中定义于 `internal/ui/theme.go`。

## 实施阶段

- [x] 阶段一：按官方 CLI 初始化 Go 原生模板并固定 MyGo v0.10.0；运行环境为 macOS Apple Silicon。
- [x] 阶段二：完成纯 UI。节点布局、格式复选框、点阵与虚线连接、原生文件/目录选择、拖放、设置、状态显示、错误复制、输出目录打开和运行中关闭确认均已实现。
- [ ] 阶段三：已完成当前窗口视觉检查、原生文件选择/探测和真实分离；窗口缩放、拖放、启动/内存/CPU/体积测量仍待验证。
- [x] 阶段四：三个平台的 FFmpeg/FFprobe 二进制、哈希和许可证文本已纳入 resources；Apple Silicon 使用本地静态源码构建，Intel macOS/Windows 使用固定上游 6.1.1 GPL 构建。应用许可证选择及发行所需的完整上游源码提供仍待发布决策。
- [x] 阶段五：实现 FFprobe 媒体探测、格式白名单、串行输出、输出流验证、不覆盖发布、进度和任务取消。
- [x] 阶段六：将真实探测和任务状态接入 UI；运行时只能用打包资源或显式的本地开发路径，不回退系统 PATH。
- [x] 阶段七：Windows AMD64、macOS AMD64、macOS ARM64 MyGo 输出包均已生成；macOS app 签名和 DMG 校验通过，Windows 绿色版资源布局正确。Windows 实机运行仍待验收。
- [ ] 阶段八：业务与 UI 验证、macOS 双架构包构建完成；Windows 实机运行、消费者签名/公证和最终发行许可审查仍待完成。

## 当前验证

- `go test ./...`：通过（MyGo headless UI 测试及媒体单元测试）。
- `go test -race ./...`：通过。
- `go vet ./...`：通过。
- `GOOS=windows/amd64`、`darwin/amd64`、`darwin/arm64` 的 `CGO_ENABLED=0 go build`：均通过；可执行文件仅作为临时验证产物保留于 `.codex-work/build-checks/`。
- 用户提供的 4.8 秒 HEVC/AAC 视频：九种选定输出格式全部成功，且 FFprobe 确认各输出只含对应的视频流或音频流；文件保留在 `.codex-work/tasks/av-split-mygo-test-outputs/split-results/`。
- 原生窗口、原生选择器、元数据展示、真实开始/进度/完成/打开目录状态：已验证；拖放待执行。
- 本机 Homebrew FFmpeg 8.0.1 配置含 `--enable-gpl`、`--enable-libx264`、`--enable-libx265`；仅供本地开发验证，不作为发行资源。
- MyGo 发行构建：macOS ARM64/AMD64 `.app` 与 DMG、Windows AMD64 GUI EXE 绿色版均构建成功；两份 DMG `hdiutil verify` 校验通过，两个 `.app` `codesign --verify --deep --strict` 通过。
- Windows 产物静态识别为 x64 GUI PE，`ffmpeg.exe` 与 `ffprobe.exe` 在应用 EXE 旁；当前 macOS 主机无法验证 Windows 实机启动。

## 已知问题

- 开发时可用 `AV_SPLIT_FFMPEG` 与 `AV_SPLIT_FFPROBE` 指定本地测试工具。
- QQ 占位符需要提供正式号码。
- 尚未执行 Windows 实机运行验证、Developer ID 签名/公证或完整发行源码与许可证审查。
