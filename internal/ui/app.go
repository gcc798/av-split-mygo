package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"av-split-mygo/internal/ffmpeg"
	"av-split-mygo/internal/media"
	"av-split-mygo/internal/task"
	"github.com/egoist/mygo"
	mygoUI "github.com/egoist/mygo/ui"
)

// App 保存窗口展示状态，并把系统交互转交给 MyGo 桌面 API。
type App struct {
	window        *mygo.Window
	inputPath     string
	inputSize     int64
	inputName     string
	mediaInfo     *media.MediaInfo
	probeCancel   context.CancelFunc
	probeID       uint64
	probeLoading  bool
	videoFormats  map[string]bool
	audioFormats  map[string]bool
	outputSameDir bool
	outputDir     string
	closeConfirm  bool
	closeWhenDone bool
	status        string
	manager       *task.Manager
	taskState     task.State
	binaries      ffmpeg.Binaries
}

// New 创建带有产品默认格式选择的界面状态。
func New() *App {
	return &App{
		videoFormats:  map[string]bool{"MP4": true},
		audioFormats:  map[string]bool{"MP3": true},
		outputSameDir: true,
		taskState:     task.State{Status: task.Idle},
	}
}

// Attach 注册依赖窗口生命周期的系统文件拖放事件。
func (a *App) Attach(window *mygo.Window) {
	a.window = window
	resourcesDirectory, err := mygo.App.Path(mygo.PathResources)
	if err == nil {
		a.binaries, err = ffmpeg.Resolve(resourcesDirectory)
	}
	if ffmpegPath, ffprobePath := os.Getenv("AV_SPLIT_FFMPEG"), os.Getenv("AV_SPLIT_FFPROBE"); ffmpegPath != "" && ffprobePath != "" {
		a.binaries, err = ffmpeg.ResolveExplicitPaths(ffmpegPath, ffprobePath)
	}
	if err != nil {
		a.status = "媒体引擎资源未安装，暂不能开始处理"
	} else {
		a.manager = task.NewManager(a.binaries.FFmpeg, a.binaries.FFprobe, func(state task.State) {
			window.Update(func() {
				if state.ID < a.taskState.ID {
					return
				}
				a.taskState = state
				if a.closeWhenDone && state.Status != task.Running {
					a.closeWhenDone = false
					window.Close()
				}
			})
		})
	}
	window.OnClose(func(event *mygo.CloseEvent) {
		if a.taskState.Status == task.Running {
			event.PreventDefault()
			a.closeConfirm = true
			window.Invalidate()
			return
		}
		if a.probeCancel != nil {
			a.probeCancel()
		}
	})
	window.OnFileDrop(func(event *mygo.FileDropEvent) {
		if a.taskState.Status == task.Running {
			return
		}
		if len(event.Paths) > 1 {
			a.status = "当前版本仅支持单个视频文件"
			window.Invalidate()
			return
		}
		if len(event.Paths) == 1 {
			a.setInput(event.Paths[0])
		}
	})
}

// View 根据应用状态构建原生界面。
func (a *App) View(c *mygoUI.Context) {
	mygoUI.Column(c).Fill().Background(cardColor).Children(func() {
		a.titlebar(c)
		mygoUI.Box(c).Grow(1).Draw(func(p *mygoUI.Painter, r mygoUI.Rect) {
			drawDots(p, r)
		}).Children(func() {
			a.workflow(c)
			mygoUI.Text(c, "问题反馈，功能定制，请联系作者QQ "+authorQQ).Absolute().Left(24).Bottom(16).FontSize(12).TextColor(mutedColor)
		})
		a.actionbar(c)
		a.closeConfirmation(c)
	})
}

func (a *App) titlebar(c *mygoUI.Context) {
	bar := c.TitleBar()
	height := max(float32(36), bar.Height)
	mygoUI.Row(c).Height(height).Padding(0, bar.Right+12, 0, bar.Left+12).Gap(10).AlignItems(mygoUI.Center).DragWindow().BorderWidth(0, 0, 1, 0).BorderColor(lineColor).Children(func() {
		icon(c, 26, blueColor, drawBrandIcon)
		mygoUI.Text(c, appName).FontSize(16).Bold().TextColor(inkColor)
	})
}

func (a *App) workflow(c *mygoUI.Context) {
	mygoUI.Box(c).Fill().Draw(func(p *mygoUI.Painter, r mygoUI.Rect) {
		drawConnections(p, r, a.videoSelected(), a.audioSelected())
	}).Children(func() {
		mygoUI.Row(c).Fill().Padding(24, 28).Gap(24).AlignItems(mygoUI.Center).Children(func() {
			mygoUI.Column(c).Grow(1.25).AlignItems(mygoUI.Center).Children(func() {
				a.inputNode(c)
			})
			mygoUI.Column(c).Grow(1.6).AlignItems(mygoUI.Center).Gap(48).Children(func() {
				a.formatNode(c, "视频", []string{"MP4", "MOV", "MKV", "AVI"}, a.videoFormats, blueColor, "video")
				a.formatNode(c, "音频", []string{"MP3", "WAV", "M4A", "AAC", "FLAC"}, a.audioFormats, greenColor, "audio")
			})
			mygoUI.Column(c).Grow(1).AlignItems(mygoUI.Center).Children(func() {
				a.outputNode(c)
			})
		})
	})
}

func (a *App) inputNode(c *mygoUI.Context) {
	card := mygoUI.Column(c).FillWidth().MaxWidth(340).Padding(16).Gap(14).Radius(14).Background(cardColor).Border(1, lineColor).Shadow(0, 5, 18, 0, mygoUI.RGBA(27, 46, 72, 0.08))
	card.Children(func() {
		mygoUI.Row(c).Gap(10).AlignItems(mygoUI.Center).Children(func() {
			icon(c, 24, inkColor, drawVideoFileIcon)
			mygoUI.Text(c, "输入视频").FontSize(18).Bold().TextColor(inkColor)
			mygoUI.Spacer(c).Grow(1)
			if a.inputPath != "" {
				if mygoUI.Button(c, "⟳ 更换").Label("更换视频").Clicked() {
					go a.chooseInput()
				}
			}
		})
		if a.inputPath == "" {
			box := mygoUI.Column(c).FillWidth().Height(116).Center().Gap(7).Padding(12).Radius(12).Background(mygoUI.Hex("#F3F7FD")).Border(1, mygoUI.Hex("#E3EAF4")).Focusable()
			box.Cursor(mygoUI.CursorPointer)
			box.Children(func() {
				mygoUI.Text(c, "＋").FontSize(28).TextColor(blueColor)
				mygoUI.Text(c, "点击选择或拖入视频").FontSize(14).Bold().TextColor(inkColor)
				mygoUI.Text(c, "MP4 · MOV · MKV · AVI").FontSize(12).TextColor(mutedColor)
			})
			if box.Clicked() {
				go a.chooseInput()
			}
			return
		}
		mygoUI.Row(c).FillWidth().Gap(12).AlignItems(mygoUI.Center).Padding(12).Radius(12).Background(mygoUI.Hex("#F3F7FD")).Children(func() {
			mygoUI.Box(c).Size(52, 56).Center().Radius(10).Background(mygoUI.Hex("#E0EDFF")).Children(func() {
				mygoUI.Text(c, "▶").FontSize(23).TextColor(blueColor)
			})
			mygoUI.Column(c).Grow(1).Gap(5).Children(func() {
				mygoUI.Text(c, a.inputName).FontSize(14).Bold().MaxWidth(220).Tooltip(a.inputName)
				mygoUI.Text(c, fmt.Sprintf("%s · %s", strings.ToUpper(strings.TrimPrefix(filepath.Ext(a.inputName), ".")), formatSize(a.inputSize))).FontSize(12).TextColor(mutedColor)
				detail := "等待媒体分析"
				if a.probeLoading {
					detail = "正在分析媒体..."
				} else if a.mediaInfo != nil {
					detail = fmt.Sprintf("%s · %s · %s", formatDuration(a.mediaInfo.Duration), streamDescription(a.mediaInfo), a.mediaInfo.Container)
				}
				mygoUI.Text(c, detail).FontSize(11).TextColor(mutedColor)
			})
		})
	})
}

func (a *App) formatNode(c *mygoUI.Context, title string, formats []string, selected map[string]bool, accent mygoUI.Color, key string) {
	card := mygoUI.Column(c).FillWidth().MaxWidth(460).Padding(16).Gap(14).Radius(14).Background(cardColor).Border(1, lineColor).Shadow(0, 5, 18, 0, mygoUI.RGBA(27, 46, 72, 0.08))
	card.Draw(func(p *mygoUI.Painter, r mygoUI.Rect) {
		p.Fill(mygoUI.Rect{X: r.X, Y: r.Y + 10, W: 4, H: r.H - 20}, accent, 2)
	})
	card.Children(func() {
		mygoUI.Row(c).Gap(10).AlignItems(mygoUI.Center).Children(func() {
			if key == "audio" {
				mygoUI.Text(c, "♫").FontSize(24).TextColor(accent)
			} else {
				icon(c, 24, accent, drawFilmIcon)
			}
			mygoUI.Text(c, title).FontSize(18).Bold().TextColor(inkColor)
		})
		mygoUI.Row(c).Wrap().Gap(7).Children(func() {
			for _, format := range formats {
				value := selected[format]
				if mygoUI.Checkbox(c.Key(key+"-"+format), &value, format).Padding(6, 9).Radius(8).Background(mygoUI.Hex("#F7F9FC")).Border(1, lineColor).Disabled(a.taskState.Status == task.Running).Changed() {
					selected[format] = value
				}
			}
		})
	})
}

func (a *App) outputNode(c *mygoUI.Context) {
	card := mygoUI.Column(c).FillWidth().MaxWidth(300).Padding(16).Gap(14).Radius(14).Background(cardColor).Border(1, lineColor).Shadow(0, 5, 18, 0, mygoUI.RGBA(27, 46, 72, 0.08))
	card.Draw(func(p *mygoUI.Painter, r mygoUI.Rect) {
		p.Fill(mygoUI.Rect{X: r.X, Y: r.Y + 10, W: 4, H: r.H - 20}, purpleColor, 2)
	})
	card.Children(func() {
		mygoUI.Row(c).Gap(10).AlignItems(mygoUI.Center).Children(func() {
			icon(c, 24, purpleColor, drawFolderIcon)
			mygoUI.Text(c, "输出目录").FontSize(18).Bold().TextColor(inkColor)
		})
		mygoUI.RadioGroup(c, func() {
			mygoUI.Radio(c, &a.outputSameDir, true, "与源文件同目录").Disabled(a.taskState.Status == task.Running)
			mygoUI.Row(c).Gap(7).AlignItems(mygoUI.Center).Children(func() {
				mygoUI.Radio(c, &a.outputSameDir, false, "指定目录").Disabled(a.taskState.Status == task.Running)
				button := mygoUI.Button(c, "").Size(34, 30).Label("选择输出目录").Tooltip("选择输出目录").Disabled(a.outputSameDir)
				button.Children(func() {
					color := inkColor
					if a.outputSameDir {
						color = mutedColor
					}
					icon(c, 16, color, drawFolderIcon)
				})
				if button.Clicked() {
					go a.chooseOutputDirectory()
				}
			})
		})
		if !a.outputSameDir {
			path := a.outputDir
			if path == "" {
				path = "请选择目录"
			} else if len(path) > 34 {
				path = "…" + path[len(path)-31:]
			}
			mygoUI.Text(c, path).FontSize(11).TextColor(mutedColor).Tooltip(a.outputDir)
		}
	})
}

func (a *App) actionbar(c *mygoUI.Context) {
	mygoUI.Row(c).Height(72).Padding(14, 24).Gap(12).AlignItems(mygoUI.Center).BorderWidth(1, 0, 0, 0).BorderColor(lineColor).Children(func() {
		if a.taskState.Status == task.Running {
			progress := "处理中"
			if a.taskState.OverallFraction >= 0 {
				progress = fmt.Sprintf("处理中 %d%%", int(a.taskState.OverallFraction*100))
			}
			mygoUI.Text(c, fmt.Sprintf("%s · %s · %d/%d", progress, a.taskState.CurrentFormat, a.taskState.Completed, a.taskState.Total)).Grow(1).FontSize(13).TextColor(mutedColor)
			if mygoUI.Button(c.Key("cancel"), "取消").Label("取消处理").Clicked() {
				a.manager.Cancel(a.taskState.ID)
			}
		} else if a.status != "" {
			mygoUI.Text(c, a.status).Grow(1).FontSize(13).TextColor(mutedColor)
		} else if a.taskState.Status != task.Idle {
			label := fmt.Sprintf("已完成 %d/%d", a.taskState.Succeeded, a.taskState.Total)
			switch a.taskState.Status {
			case task.Success:
				label = "分离完成"
			case task.PartialSuccess:
				label = "部分格式处理失败"
			case task.Cancelled:
				label = "处理已取消"
			case task.Failed:
				label = "处理失败"
			}
			mygoUI.Text(c, label).Grow(1).FontSize(13).TextColor(mutedColor).Tooltip(a.taskState.Error)
			if a.taskState.Error != "" && mygoUI.Button(c.Key("copy-error"), "复制错误").Clicked() {
				mygo.Clipboard.WriteText(a.taskState.Error)
			}
			if a.taskState.Succeeded > 0 && mygoUI.Button(c.Key("open-output"), "打开目录").Clicked() {
				mygo.Shell.OpenPath(a.outputDirectory())
			}
		} else {
			mygoUI.Spacer(c).Grow(1)
		}
		if a.taskState.Status == task.Running {
			return
		}
		mygoUI.PrimaryButton(c.Key("start"), "▶  开始").Width(160).Height(42).Disabled(!a.canStart()).OnClick(a.startTask)
	})
}

func (a *App) closeConfirmation(c *mygoUI.Context) {
	mygoUI.Modal(c, &a.closeConfirm, func() {
		mygoUI.Column(c).Width(420).MaxWidthPercent(90).Padding(22).Gap(14).Radius(12).Background(cardColor).Children(func() {
			mygoUI.Text(c, "任务仍在运行").FontSize(18).Bold().TextColor(inkColor)
			mygoUI.Text(c, "关闭窗口将停止当前格式处理。是否取消任务并退出？").FontSize(14).TextColor(mutedColor)
			mygoUI.Row(c).Gap(10).Children(func() {
				if mygoUI.Button(c, "继续处理").Clicked() {
					a.closeConfirm = false
				}
				if mygoUI.PrimaryButton(c, "取消任务并退出").Clicked() {
					a.closeConfirm = false
					a.closeWhenDone = true
					a.manager.Cancel(a.taskState.ID)
				}
			})
		})
	})
}

func (a *App) chooseInput() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  a.window,
		Title:   "选择视频",
		Filters: []mygo.FileFilter{{Name: "视频", Extensions: []string{"mp4", "mov", "mkv", "avi"}}},
	})
	if err != nil {
		a.window.Update(func() { a.status = "无法打开文件选择窗口" })
		return
	}
	if len(paths) > 0 {
		a.setInput(paths[0])
	}
}

func (a *App) chooseOutputDirectory() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.window, Title: "选择输出目录", Directory: true})
	if err != nil {
		a.window.Update(func() { a.status = "无法打开目录选择窗口" })
		return
	}
	if len(paths) > 0 {
		a.window.Update(func() {
			a.outputDir = paths[0]
			a.outputSameDir = false
			a.status = ""
		})
	}
}

func (a *App) setInput(path string) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		a.window.Update(func() { a.status = "无法读取所选文件" })
		return
	}
	a.window.Update(func() {
		if a.probeCancel != nil {
			a.probeCancel()
		}
		a.probeID++
		probeID := a.probeID
		ctx, cancel := context.WithCancel(context.Background())
		a.probeCancel = cancel
		a.probeLoading = true
		a.mediaInfo = nil
		a.inputPath = path
		a.inputName = filepath.Base(path)
		a.inputSize = info.Size()
		a.status = ""
		go func() {
			mediaInfo, err := media.Probe(ctx, a.binaries.FFprobe, path)
			a.window.Update(func() {
				if a.probeID != probeID {
					return
				}
				a.probeLoading = false
				a.probeCancel = nil
				if err != nil {
					a.status = "无法分析视频：" + err.Error()
					return
				}
				a.mediaInfo = &mediaInfo
				if len(mediaInfo.AudioStreams) == 0 {
					a.status = "未检测到音轨，仅可导出视频"
				}
			})
		}()
	})
}

func (a *App) startTask() {
	if !a.canStart() || a.manager == nil || a.mediaInfo == nil {
		return
	}
	request := media.Request{InputPath: a.inputPath, OutputDirectory: a.outputDirectory()}
	for _, format := range []struct {
		name string
		to   media.VideoFormat
	}{{"MP4", media.VideoMP4}, {"MOV", media.VideoMOV}, {"MKV", media.VideoMKV}, {"AVI", media.VideoAVI}} {
		if a.videoFormats[format.name] {
			request.VideoFormats = append(request.VideoFormats, format.to)
		}
	}
	for _, format := range []struct {
		name string
		to   media.AudioFormat
	}{{"MP3", media.AudioMP3}, {"WAV", media.AudioWAV}, {"M4A", media.AudioM4A}, {"AAC", media.AudioAAC}, {"FLAC", media.AudioFLAC}} {
		if a.audioFormats[format.name] {
			request.AudioFormats = append(request.AudioFormats, format.to)
		}
	}
	if _, err := a.manager.Start(context.Background(), request, *a.mediaInfo); err != nil {
		a.status = "无法开始处理：" + err.Error()
	}
}

func (a *App) outputDirectory() string {
	if a.outputSameDir {
		return filepath.Dir(a.inputPath)
	}
	return a.outputDir
}

func formatDuration(duration time.Duration) string {
	if duration <= 0 {
		return "时长未知"
	}
	total := int(duration.Seconds())
	return fmt.Sprintf("%02d:%02d:%02d", total/3600, total/60%60, total%60)
}

func streamDescription(info *media.MediaInfo) string {
	if len(info.VideoStreams) == 0 {
		return "无视频流"
	}
	video := info.VideoStreams[0]
	description := fmt.Sprintf("%s %dx%d", video.Codec, video.Width, video.Height)
	if len(info.AudioStreams) == 0 {
		return description + " · 无音轨"
	}
	return description + " · 音轨 " + info.AudioStreams[0].Codec
}

func (a *App) videoSelected() bool { return hasSelected(a.videoFormats) }
func (a *App) audioSelected() bool { return hasSelected(a.audioFormats) }

func (a *App) canStart() bool {
	if a.inputPath == "" || a.probeLoading || a.mediaInfo == nil || a.manager == nil || (!a.videoSelected() && !a.audioSelected()) {
		return false
	}
	if a.audioSelected() && len(a.mediaInfo.AudioStreams) == 0 {
		return false
	}
	if !a.outputSameDir && a.outputDir == "" {
		return false
	}
	return true
}

func hasSelected(formats map[string]bool) bool {
	for _, selected := range formats {
		if selected {
			return true
		}
	}
	return false
}

func formatSize(size int64) string {
	if size >= 1<<30 {
		return fmt.Sprintf("%.2f GB", float64(size)/(1<<30))
	}
	if size >= 1<<20 {
		return fmt.Sprintf("%.1f MB", float64(size)/(1<<20))
	}
	return fmt.Sprintf("%.0f KB", float64(size)/1024)
}
