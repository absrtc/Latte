package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"latte"
	"latte/internal/config"
	"latte/internal/engine"
	"latte/internal/record"
	"latte/internal/vision"
	"latte/internal/win"
)

const usage = `latte-tools record <name> [--no-reset] [--cannon]  record a route into scripts/paths/<name>.lua; F3 stops
                                       --cannon: walks you to the cannon first; flight is timed until you press F4 on landing
latte-tools check                      list which prompts are on screen, your speed and bag
latte-tools shot [name]                save a screenshot of Roblox to shots/
latte-tools crop <shot> <name> [x y w h]  turn a prompt screenshot into a template in assets/templates/
latte-tools rdp                        set up this account's Remote Desktop to keep drawing when minimised
Run it from the Latte folder.`

func main() {
	win.Init()
	var out io.Writer = os.Stdout
	if f, err := os.OpenFile("latte.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer f.Close()
		out = io.MultiWriter(os.Stdout, f)
	}
	logger := log.New(out, "", log.Ldate|log.Ltime)
	if len(os.Args) < 2 {
		fmt.Println(usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "shot":
		err = shot(os.Args[2:])
	case "record":
		err = recordRoute(logger, os.Args[2:])
	case "check":
		err = check(logger)
	case "crop":
		err = crop(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Println(usage)
	case "rdp":
		err = rdpSetup()
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		logger.Fatal(err)
	}
}

func recordRoute(logger *log.Logger, args []string) error {
	noReset, cannon := false, false
	for _, a := range args[min(1, len(args)):] {
		switch a {
		case "--no-reset":
			noReset = true
		case "--cannon":
			cannon = true
		default:
			return errors.New("usage: latte-tools record <name> [--no-reset] [--cannon]")
		}
	}
	if len(args) == 0 {
		return errors.New("usage: latte-tools record <name> [--no-reset] [--cannon]")
	}
	out := filepath.Join("scripts", "paths", args[0]+".lua")
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s already exists, pick another name or delete it", out)
	}
	cfg, err := config.Load("latte.yml")
	if err != nil {
		return err
	}
	if !noReset {
		ctx, stop := context.WithCancel(context.Background())
		go watchStopKey(stop)
		e, err := engine.New(ctx, cfg, latte.Files(), logger)
		if err != nil {
			return err
		}
		if err := e.Reset(); err != nil {
			return err
		}
		if cannon {
			logger.Print("walking to the cannon")
			if err := e.GotoCannon(); err != nil {
				return err
			}
		}
		stop()
		win.ReleaseAll()
		for win.Pressed(0x72) {
			time.Sleep(20 * time.Millisecond)
		}
	}

	ctx, stop := context.WithCancel(context.Background())
	go watchStopKey(stop)
	if cannon {
		logger.Print("recording: press E to launch, fly there, press F4 the moment you land, walk to the spot, then F3")
	} else {
		logger.Print("recording: walk the route now, press F3 when you're there")
	}
	events := record.Record(ctx)
	if len(events) == 0 {
		return errors.New("nothing was recorded")
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	slot := cfg.HiveSlot
	if noReset || cannon {
		slot = 0
	}
	text := record.ToLua(events, cfg.MoveSpeed, slot, cannon)
	if strings.HasSuffix(args[0], "_to_hive") {
		text = trimEndTaps(text)
		text += fmt.Sprintf("to_slot(%d)\n", cfg.HiveSlot)
	}
	if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
		return err
	}
	logger.Printf("saved %s (%d key events)", out, len(events))
	return nil
}

func check(logger *log.Logger) error {
	cfg, err := config.Load("latte.yml")
	if err != nil {
		return err
	}
	e, err := engine.New(context.Background(), cfg, latte.Files(), logger)
	if err != nil {
		return err
	}
	if err := e.Attach(); err != nil {
		return err
	}
	for _, name := range []string{"hive", "cannon", "clock"} {
		ok, err := e.See(name)
		if err != nil {
			return err
		}
		fmt.Printf("%-7s %v\n", name, ok)
	}
	v, b := e.Speed()
	fmt.Printf("speed   %.1f %+v\n", v, b)
	fmt.Printf("bag     %.0f%%\n", e.Bag()*100)
	return nil
}

func watchStopKey(stop context.CancelFunc) {
	for !win.Pressed(0x72) {
		time.Sleep(30 * time.Millisecond)
	}
	stop()
}

func shot(args []string) error {
	w, err := win.FindRoblox()
	if err != nil {
		return err
	}
	w.Activate()
	time.Sleep(300 * time.Millisecond)
	r, err := w.ClientRect()
	if err != nil {
		return err
	}
	img, err := win.Capture(r)
	if err != nil {
		return err
	}
	name := time.Now().Format("20060102_150405")
	if len(args) > 0 {
		name = args[0]
	}
	out := filepath.Join("shots", name+".png")
	if err := writePNG(out, img); err != nil {
		return err
	}
	fmt.Printf("saved %s (%dx%d)\n", out, r.W, r.H)
	return nil
}

func crop(args []string) error {
	if len(args) != 2 && len(args) != 6 {
		return errors.New("usage: latte crop <shot.png> <name> [x y w h]")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return err
	}
	if len(args) == 6 {
		n := make([]int, 4)
		for i, s := range args[2:] {
			if n[i], err = strconv.Atoi(s); err != nil {
				return fmt.Errorf("%q is not a number", s)
			}
		}
		r := image.Rect(n[0], n[1], n[0]+n[2], n[1]+n[3]).Add(src.Bounds().Min)
		dst := image.NewRGBA(image.Rect(0, 0, n[2], n[3]))
		draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
		src = dst
	}
	out := filepath.Join("assets", "templates", args[1]+".png")
	if err := writePNG(out, vision.MakeMask(src)); err != nil {
		return err
	}
	fmt.Println("saved", out)
	return nil
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func rdpSetup() error {
	if win.RemoteSession() {
		return errors.New("this is the remote session: run latte-tools rdp on the PC and account you connect from")
	}
	if err := win.KeepRDPDrawing(); err != nil {
		return err
	}
	fmt.Println(`Remote Desktop on this account now keeps drawing when its window is minimised.
Close and reopen any Remote Desktop windows for it to apply. In the session:
  - set the Remote Desktop display to 1920x1080 (Show Options > Display) so the UI matches
  - maximise Roblox, then run latte there as usual
  - minimising is fine; disconnecting (closing the window) stops the screen and Latte with it`)
	return nil
}

func trimEndTaps(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for len(lines) > 0 {
		last := lines[len(lines)-1]
		if !strings.HasPrefix(last, `tap("e"`) && !strings.HasPrefix(last, "sleep(") {
			break
		}
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n") + "\n"
}
