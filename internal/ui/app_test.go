package ui

import (
	"testing"

	"av-split-mygo/internal/task"
	mygoUI "github.com/egoist/mygo/ui"
)

func TestWorkflowViewAndFormatSelection(t *testing.T) {
	app := New()
	if app.taskState.Status != task.Idle {
		t.Fatalf("new app task state = %q, want idle", app.taskState.Status)
	}
	tester := mygoUI.NewTester(app.View, 1200, 650)
	for _, label := range []string{"输入视频", "视频", "音频", "输出目录", "开始"} {
		if !tester.HasText(label) {
			t.Errorf("view is missing %q; text: %q", label, tester.Texts())
		}
	}
	if app.canStart() {
		t.Fatal("start must be disabled without an input video")
	}
	if err := tester.Click("MP4"); err != nil {
		t.Fatal(err)
	}
	if app.videoSelected() {
		t.Fatal("clicking the selected MP4 option should clear it")
	}
	if !app.audioSelected() {
		t.Fatal("video format changes must not change the selected audio format")
	}
}

func TestContactInformationIsOnMainView(t *testing.T) {
	app := New()
	tester := mygoUI.NewTester(app.View, 1200, 650)
	contact := "问题反馈，功能定制，请联系作者QQ " + authorQQ
	if !tester.HasText(contact) {
		t.Errorf("main view is missing %q; text: %q", contact, tester.Texts())
	}
}
