package main

import (
	"io"
	"os"
	"strconv"
	"time"

	"latte"
	"latte/internal/agent"
	"latte/internal/config"
	"latte/internal/ui"
	"latte/internal/win"
)

func main() {
	win.Init()
	if len(os.Args) > 1 {
		os.Exit(command(os.Args[1:]))
	}
	var out io.Writer = io.Discard
	if f, err := os.OpenFile("latte.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer f.Close()
		out = f
	}
	if err := ui.Run(ui.Options{Config: "latte.yml", Files: latte.Files(), Out: out}); err != nil {
		win.Alert("Latte", err.Error())
	}
}

func command(args []string) int {
	switch args[0] {
	case "--logoff":
		if len(args) < 2 {
			return 2
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return 2
		}
		if err := win.LogoffSession(uint32(id)); err != nil {
			return 1
		}
		return 0
	case "--agent", "--join":
		if !win.RemoteSession() {
			win.Alert("Latte", "This starts Latte for the macro account, and only runs inside its Remote Desktop session. Open Latte normally on this PC instead.")
			return 1
		}
		if !win.SingleInstance(`Local\LatteAgent`) {
			return 0
		}
		go join()
		agent.Run(latte.Files())
		return 0
	case "--agent-restart":
		if !win.RemoteSession() || !win.WaitSingleInstance(`Local\LatteAgent`, 15*time.Second) {
			return 0
		}
		agent.Run(latte.Files())
		return 0
	}
	return 2
}

func join() {
	if _, err := win.FindRoblox(); err == nil {
		return
	}
	cfg, err := config.Load("latte.yml")
	if err != nil || cfg.Server == "" {
		return
	}
	link, err := config.JoinLink(cfg.Server)
	if err != nil {
		win.Alert("Latte", "Couldn't join your private server: "+err.Error())
		return
	}
	time.Sleep(5 * time.Second)
	if err := win.Open(link); err != nil {
		win.Alert("Latte", "Couldn't open Roblox in this account. Install Roblox here and sign in once, then Latte can join your private server when the session starts.")
	}
}
