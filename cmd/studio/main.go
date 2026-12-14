package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"

	webview2 "github.com/jchv/go-webview2"

	"latte/frontend"
	"latte/internal/studio"
	"latte/internal/win"
)

func main() {
	runtime.LockOSThread()
	win.Init()
	if exe, err := os.Executable(); err == nil && os.Getenv("LATTE_DEV") == "" {
		os.Chdir(filepath.Dir(exe))
	}
	cache, _ := os.UserCacheDir()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(cache, "Latte", "webview"),
		WindowOptions: webview2.WindowOptions{Title: "Latte AI Studio", Width: 1240, Height: 800, Center: true, IconId: 1},
	})
	if w == nil {
		win.Alert("Latte AI Studio", "Couldn't open the window: is the Microsoft Edge WebView2 runtime installed?")
		return
	}
	defer w.Destroy()
	s := &studio.Studio{}
	s.Send = func(detail map[string]any) {
		b, _ := json.Marshal(detail)
		js := `window.dispatchEvent(new CustomEvent("latte", {detail: ` + string(b) + `}))`
		w.Dispatch(func() { w.Eval(js) })
	}
	w.Init("window.__latteStudio = true;")
	w.Bind("goStudioImages", s.Images)
	w.Bind("goStudioLoad", s.Load)
	w.Bind("goStudioLabels", s.Labels)
	w.Bind("goStudioSave", s.Save)
	w.Bind("goStudioClasses", s.Classes)
	w.Bind("goStudioAddClass", s.AddClass)
	w.Bind("goStudioSummary", s.Summary)
	w.Bind("goStudioExport", func() { go func() { msg, err := s.Export(); s.Send(result("export", msg, err)) }() })
	w.Bind("goStudioCheck", func() { go func() { s.Send(map[string]any{"kind": "studio", "event": "setup", "setup": s.Check()}) }() })
	w.Bind("goStudioInstall", s.Install)
	w.Bind("goStudioTrain", s.Train)
	w.Bind("goStudioInstallGPU", s.InstallGPU)
	w.Bind("goStudioResume", s.Resume)
	w.Bind("goStudioStop", s.Stop)

	page := filepath.Join(cache, "Latte", "ui", "studio.html")
	os.MkdirAll(filepath.Dir(page), 0o755)
	os.WriteFile(page, []byte(frontend.Page), 0o644)
	if url := os.Getenv("LATTE_DEV"); url != "" {
		w.Navigate(url)
	} else {
		w.Navigate("file:///" + filepath.ToSlash(page))
	}
	w.Run()
	s.Stop()
}

func result(job, msg string, err error) map[string]any {
	e := ""
	if err != nil {
		e = err.Error()
	}
	return map[string]any{"kind": "studio", "event": "finished", "job": job, "ok": err == nil, "error": e, "message": msg}
}
