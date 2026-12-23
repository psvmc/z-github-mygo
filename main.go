package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/repository"
	"github-connect-helper/ui/pages"
	"github-connect-helper/util"
)

func main() {
	util.InitConsole()
	log.SetFlags(log.LstdFlags)
	mygo.Use(updater.New(updater.Options{
		Language: "zh-Hans",
		ErrorDetail: func(error) string {
			return "请检查网络连接后重试；若仍失败，可前往发布页手动下载最新版本。"
		},
	}))
	log.Printf("正在启动 %s…", Title)

	mygo.App.WhenReady(func() {
		store, err := repository.Open()
		if err != nil {
			log.Fatalf("无法初始化本地数据库：%v", err)
		}
		mygo.App.OnQuit(func() {
			if err := store.Close(); err != nil {
				log.Printf("关闭本地数据库失败：%v", err)
			}
		})
		st := pages.NewState(store)
		var win *mygo.Window
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:             Title,
			Width:             1040,
			Height:            720,
			MinWidth:          800,
			MinHeight:         560,
			StateKey:          "main",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			Content:           ui.View(func() { appView(st, win) }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatalf("应用运行失败：%v", err)
	}
}
