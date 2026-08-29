package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"

	"fyne.io/systray" // Изменено: вместо getlantern/systray
	webview "github.com/webview/webview_go"
)

var w webview.WebView
var isVisible = true

func main() {
	go systray.Run(onReady, onExit)

	w = webview.New(false)
	defer w.Destroy()
	w.SetTitle("DeepSeek")
	w.SetSize(1200, 800, webview.HintNone)
	w.Navigate("https://chat.deepseek.com")
	w.Run()
}

func createIcon() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 256, 256))

	// Синий фон
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			img.Set(x, y, color.RGBA{R: 41, G: 98, B: 255, A: 255})
		}
	}

	// Белый круг
	for y := 64; y < 192; y++ {
		for x := 64; x < 192; x++ {
			dx := x - 128
			dy := y - 128
			if dx*dx+dy*dy <= 64*64 {
				img.Set(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}

	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	if err != nil {
		panic(err)
	}

	return buf.Bytes()
}

func onReady() {
	iconData := createIcon()

	systray.SetIcon(iconData)
	systray.SetTitle("DeepSeek")
	systray.SetTooltip("DeepSeek Client")

	mShow := systray.AddMenuItem("Показать/Скрыть", "Ctrl+Alt+D")
	mQuit := systray.AddMenuItem("Выход", "Закрыть приложение")

	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				toggleWindow()
			case <-mQuit.ClickedCh:
				systray.Quit()
				w.Destroy()
			}
		}
	}()
}

func onExit() {
	// Очистка при выходе
}

func toggleWindow() {
	isVisible = !isVisible
	// Здесь можно добавить логику показа/скрытия окна
}
