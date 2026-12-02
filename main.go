package main

import (
	"log"

	"av-split-mygo/internal/ui"

	"github.com/egoist/mygo"
	mygoUI "github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		application := ui.New()
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:         "音视频分离助手",
			Width:         1200,
			Height:        650,
			MinWidth:      980,
			MinHeight:     560,
			StateKey:      "main",
			TitleBarStyle: mygo.TitleBarHidden,
			Content:       mygoUI.View(application.View),
		})
		application.Attach(window)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
