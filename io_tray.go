package main

import (
	webview "github.com/webview/webview_go"
)

func main1() {
	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle("DeepSeek")
	w.SetSize(1200, 800, webview.HintNone)
	w.Navigate("https://chat.deepseek.com")
	w.Run()
}
