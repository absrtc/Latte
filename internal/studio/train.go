package studio

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

type trainer struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type Setup struct {
	Python      string `json:"python"`
	Ultralytics string `json:"ultralytics"`
	GPU         bool   `json:"gpu"`
	Error       string `json:"error"`
	Model       string `json:"model"`
	Running     bool   `json:"running"`
	Card        string `json:"card"`
	Done        int    `json:"done"`
	Epochs      int    `json:"epochs"`
}

type TrainOptions struct {
	Epochs  int  `json:"epochs"`
	Size    int  `json:"size"`
	Scratch bool `json:"scratch"`
}

func hidden(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

func (s *Studio) Check() Setup {
	var st Setup
	s.mu.Lock()
	st.Running = s.train != nil
	s.mu.Unlock()
	if info, err := os.Stat(filepath.Join(modelsDir, "latest.pt")); err == nil {
		st.Model = info.ModTime().Format("Jan 2 3:04 PM")
	}
	if out, err := hidden(exec.Command("nvidia-smi", "--query-gpu=name", "--format=csv,noheader")).Output(); err == nil {
		st.Card = strings.TrimSpace(strings.Split(string(out), "\n")[0])
	}
	st.Done, st.Epochs = progress()
	out, err := hidden(exec.Command("python", "--version")).CombinedOutput()
	if err != nil {
		st.Error = "Python isn't installed or isn't on PATH. Install Python from python.org (tick \"Add to PATH\")."
		return st
	}
	st.Python = strings.TrimSpace(string(out))
	probe := "import ultralytics, torch; print(ultralytics.__version__); print(torch.cuda.is_available())"
	out, err = hidden(exec.Command("python", "-c", probe)).CombinedOutput()
	if err != nil {
		return st
	}
	lines := strings.Fields(string(out))
	if len(lines) >= 2 {
		st.Ultralytics, st.GPU = lines[0], lines[1] == "True"
	}
	return st
}

func (s *Studio) Install() error {
	return s.run(func(ctx context.Context) error {
		s.log("Installing Ultralytics (this downloads PyTorch, which is big; give it a few minutes)...")
		return s.stream(ctx, "python", "-m", "pip", "install", "--upgrade", "ultralytics")
	}, "install")
}

var cudaIndexes = []string{"cu130", "cu129", "cu128", "cu126"}

func (s *Studio) InstallGPU() error {
	return s.run(func(ctx context.Context) error {
		for _, idx := range cudaIndexes {
			s.log("Installing PyTorch for NVIDIA graphics cards (" + idx + "), a download of a few GB...")
			err := s.stream(ctx, "python", "-m", "pip", "install", "--upgrade", "--force-reinstall", "--no-deps", "torch", "torchvision", "--index-url", "https://download.pytorch.org/whl/"+idx)
			if err == nil || ctx.Err() != nil {
				return err
			}
			s.log("That one didn't work, trying the next...")
		}
		return errors.New("couldn't find a PyTorch build for your graphics card and Python version; Python 3.12 has the widest support")
	}, "gpu")
}

func progress() (done, epochs int) {
	b, err := os.ReadFile(filepath.Join(runsDir, "latte", "results.csv"))
	if err != nil {
		return 0, 0
	}
	done = max(0, len(strings.Split(strings.TrimSpace(string(b)), "\n"))-1)
	args, _ := os.ReadFile(filepath.Join(runsDir, "latte", "args.yaml"))
	for _, line := range strings.Split(string(args), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "epochs:"); ok {
			fmt.Sscan(strings.TrimSpace(v), &epochs)
		}
	}
	return done, epochs
}

func (s *Studio) Resume() error {
	last, _ := filepath.Abs(filepath.Join(runsDir, "latte", "weights", "last.pt"))
	if _, err := os.Stat(last); err != nil {
		return errors.New("there's no training to resume")
	}
	return s.run(func(ctx context.Context) error {
		done, epochs := progress()
		s.log(fmt.Sprintf("Resuming training from epoch %d of %d...", done, epochs))
		return s.stream(ctx, "python", "-u", "-c", fmt.Sprintf(`
from ultralytics import YOLO
YOLO(%q).train(resume=True)
%s`, filepath.ToSlash(last), finishScript()))
	}, "train")
}

func finishScript() string {
	runs, _ := filepath.Abs(runsDir)
	models, _ := filepath.Abs(modelsDir)
	return fmt.Sprintf(`
import shutil, os
from ultralytics import YOLO
best = os.path.join(%q, "latte", "weights", "best.pt")
os.makedirs(%q, exist_ok=True)
shutil.copy(best, os.path.join(%q, "latest.pt"))
YOLO(best).export(format="onnx")
shutil.copy(best.replace(".pt", ".onnx"), os.path.join(%q, "latest.onnx"))
print("Saved the model to ai/models/latest.pt and latest.onnx")
`, filepath.ToSlash(runs), filepath.ToSlash(models), filepath.ToSlash(models), filepath.ToSlash(models))
}

func (s *Studio) Train(o TrainOptions) error {
	if _, err := os.Stat(filepath.Join(dataDir, "data.yaml")); err != nil {
		return errors.New("export the dataset first")
	}
	o.Epochs = max(1, min(o.Epochs, 2000))
	o.Size = max(320, min(o.Size, 1920))
	data, _ := filepath.Abs(filepath.Join(dataDir, "data.yaml"))
	runs, _ := filepath.Abs(runsDir)
	models, _ := filepath.Abs(modelsDir)
	base := "yolo11n.pt"
	if o.Scratch {
		base = "yolo11n.yaml"
	}
	script := fmt.Sprintf(`
import shutil, os
from ultralytics import YOLO
model = YOLO(%q)
res = model.train(data=%q, epochs=%d, imgsz=%d, project=%q, name="latte", exist_ok=True, verbose=True)
best = os.path.join(%q, "latte", "weights", "best.pt")
os.makedirs(%q, exist_ok=True)
shutil.copy(best, os.path.join(%q, "latest.pt"))
YOLO(best).export(format="onnx", imgsz=%d)
shutil.copy(best.replace(".pt", ".onnx"), os.path.join(%q, "latest.onnx"))
print("Saved the model to ai/models/latest.pt and latest.onnx")
`, base, filepath.ToSlash(data), o.Epochs, o.Size, filepath.ToSlash(runs), filepath.ToSlash(runs), filepath.ToSlash(models), filepath.ToSlash(models), o.Size, filepath.ToSlash(models))
	return s.run(func(ctx context.Context) error {
		s.log(fmt.Sprintf("Training for %d epochs at %dpx%s...", o.Epochs, o.Size, map[bool]string{true: " from scratch", false: ""}[o.Scratch]))
		return s.stream(ctx, "python", "-u", "-c", script)
	}, "train")
}

func (s *Studio) Stop() {
	s.mu.Lock()
	t := s.train
	s.mu.Unlock()
	if t != nil {
		t.cancel()
	}
}

func (s *Studio) run(job func(context.Context) error, kind string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.train != nil {
		return errors.New("something is already running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &trainer{cancel: cancel, done: make(chan struct{})}
	s.train = t
	go func() {
		err := job(ctx)
		s.mu.Lock()
		s.train = nil
		s.mu.Unlock()
		close(t.done)
		msg := ""
		switch {
		case ctx.Err() != nil:
			msg = "Stopped."
		case err != nil:
			msg = err.Error()
		}
		s.Send(map[string]any{"kind": "studio", "event": "finished", "job": kind, "ok": err == nil && ctx.Err() == nil, "error": msg})
	}()
	return nil
}

func (s *Studio) log(line string) {
	s.Send(map[string]any{"kind": "studio", "event": "log", "line": line})
}

func (s *Studio) stream(ctx context.Context, name string, args ...string) error {
	cmd := hidden(exec.CommandContext(ctx, name, args...))
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		return err
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		sc.Split(scanLinesOrCR)
		last := time.Time{}
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			if strings.Contains(line, "%|") && time.Since(last) < 400*time.Millisecond {
				continue
			}
			last = time.Now()
			s.log(line)
		}
	}()
	err := cmd.Wait()
	pw.Close()
	wg.Wait()
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("it stopped with an error (%v); see the log above", err)
	}
	return nil
}

func scanLinesOrCR(data []byte, atEOF bool) (int, []byte, error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
