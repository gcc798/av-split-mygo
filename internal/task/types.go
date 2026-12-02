package task

import "av-split-mygo/internal/media"

// Status describes the latest state of the single active split task.
type Status string

const (
	Idle           Status = "idle"
	Running        Status = "running"
	Success        Status = "success"
	PartialSuccess Status = "partial_success"
	Failed         Status = "failed"
	Cancelled      Status = "cancelled"
)

// State is an immutable snapshot suitable for sending to the UI thread.
type State struct {
	ID              uint64               // 单调递增的任务标识。
	Status          Status               // 当前任务生命周期状态。
	CurrentFormat   string               // 正在处理的输出格式。
	OverallFraction float64              // 总体进度；未知总时长时为 -1。
	Completed       int                  // 已结束输出数，失败输出也计入。
	Succeeded       int                  // 成功发布的输出数。
	Total           int                  // 请求中的输出总数。
	Outputs         []media.OutputResult // 各格式的独立结果。
	Error           string               // 面向技术排查的错误摘要。
}
