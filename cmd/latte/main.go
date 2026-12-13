package main

import (
	"io"
	"os"

	"latte"
	"latte/internal/ui"
	"latte/internal/win"
)

func main() {
	win.Init()
	var out io.Writer = io.Discard
	if f, err := os.OpenFile("latte.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer f.Close()
		out = f
	}
	if err := ui.Run(ui.Options{Config: "latte.yml", Files: latte.Files(), Out: out}); err != nil {
		win.Alert("Latte", err.Error())
	}
}
