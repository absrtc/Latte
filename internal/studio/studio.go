package studio

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

const (
	shotsDir  = "ai_shots"
	tokensDir = "ai/tokens"
	labelsDir = "ai/labels"
	dataDir   = "ai/dataset"
	modelsDir = "ai/models"
	runsDir   = "ai/runs"
)

type Box struct {
	Class string  `json:"cls"`
	Duped bool    `json:"duped"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

type Labels struct {
	Done  bool  `json:"done"`
	Boxes []Box `json:"boxes"`
}

type Image struct {
	Path  string `json:"path"`
	Boxes int    `json:"boxes"`
	Done  bool   `json:"done"`
}

type Class struct {
	ID   string `json:"id"`
	Icon string `json:"icon"`
}

type Studio struct {
	mu    sync.Mutex
	train *trainer
	Send  func(map[string]any)
}

func labelPath(img string) string {
	rel := strings.TrimPrefix(filepath.ToSlash(img), shotsDir+"/")
	return filepath.Join(labelsDir, filepath.FromSlash(strings.TrimSuffix(rel, filepath.Ext(rel))+".json"))
}

func safe(img string) (string, error) {
	clean := filepath.ToSlash(filepath.Clean(img))
	if !strings.HasPrefix(clean, shotsDir+"/") || strings.Contains(clean, "..") {
		return "", errors.New("that image isn't in ai_shots")
	}
	return clean, nil
}

func (s *Studio) Images() ([]Image, error) {
	var out []Image
	err := filepath.WalkDir(shotsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if d.IsDir() || (ext != ".jpg" && ext != ".png") {
			return nil
		}
		img := Image{Path: filepath.ToSlash(p)}
		if l, err := readLabels(img.Path); err == nil {
			img.Boxes, img.Done = len(l.Boxes), l.Done
		}
		out = append(out, img)
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return out, err
}

func (s *Studio) Load(img string) (string, error) {
	p, err := safe(img)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	mime := "image/jpeg"
	if strings.HasSuffix(strings.ToLower(p), ".png") {
		mime = "image/png"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}

func readLabels(img string) (Labels, error) {
	var l Labels
	b, err := os.ReadFile(labelPath(img))
	if err != nil {
		return l, err
	}
	return l, json.Unmarshal(b, &l)
}

func (s *Studio) Labels(img string) (Labels, error) {
	p, err := safe(img)
	if err != nil {
		return Labels{}, err
	}
	l, err := readLabels(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Labels{Boxes: []Box{}}, nil
	}
	if l.Boxes == nil {
		l.Boxes = []Box{}
	}
	return l, err
}

func (s *Studio) Save(img string, l Labels) error {
	p, err := safe(img)
	if err != nil {
		return err
	}
	for i := range l.Boxes {
		b := &l.Boxes[i]
		b.X, b.Y = clamp(b.X), clamp(b.Y)
		b.W, b.H = min(clamp(b.W), 1-b.X), min(clamp(b.H), 1-b.Y)
	}
	out := labelPath(p)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, b, 0o644)
}

func clamp(v float64) float64 { return max(0, min(1, v)) }

var extraTokens = []string{"bear_morph"}

var validID = regexp.MustCompile(`^[a-z0-9_]{2,40}$`)

func (s *Studio) AddClass(id, icon string) error {
	id = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(id, " ", "_")))
	if !validID.MatchString(id) || id == "sprinkler" || strings.HasSuffix(id, "_duped") {
		return errors.New("use 2-40 letters, numbers or spaces for the name")
	}
	data, ok := strings.CutPrefix(icon, "data:image/png;base64,")
	if !ok {
		return errors.New("the icon must be a PNG")
	}
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(tokensDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(tokensDir, id+".png"), b, 0o644)
}

func (s *Studio) Classes() []Class {
	var out []Class
	seen := map[string]bool{}
	entries, _ := os.ReadDir(tokensDir)
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".png") {
			continue
		}
		icon := ""
		if b, err := os.ReadFile(filepath.Join(tokensDir, e.Name())); err == nil {
			icon = "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
		}
		id := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		seen[id] = true
		out = append(out, Class{ID: id, Icon: icon})
	}
	for _, id := range extraTokens {
		if !seen[id] {
			out = append(out, Class{ID: id})
		}
	}
	slices.SortFunc(out, func(a, b Class) int { return strings.Compare(a.ID, b.ID) })
	return append(out, Class{ID: "sprinkler"})
}

func (s *Studio) classNames() []string {
	var tokens []string
	for _, c := range s.Classes() {
		if c.ID != "sprinkler" {
			tokens = append(tokens, c.ID)
		}
	}
	names := append(append([]string{}, tokens...), "sprinkler")
	for _, t := range tokens {
		names = append(names, t+"_duped")
	}
	return names
}

type Summary struct {
	Images  int            `json:"images"`
	Done    int            `json:"done"`
	Boxes   int            `json:"boxes"`
	Classes map[string]int `json:"classes"`
}

func (s *Studio) Summary() (Summary, error) {
	imgs, err := s.Images()
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{Images: len(imgs), Classes: map[string]int{}}
	for _, img := range imgs {
		if !img.Done {
			continue
		}
		sum.Done++
		l, _ := readLabels(img.Path)
		for _, b := range l.Boxes {
			sum.Boxes++
			name := b.Class
			if b.Duped {
				name += "_duped"
			}
			sum.Classes[name]++
		}
	}
	return sum, nil
}

func (s *Studio) Export() (string, error) {
	imgs, err := s.Images()
	if err != nil {
		return "", err
	}
	names := s.classNames()
	index := map[string]int{}
	for i, n := range names {
		index[n] = i
	}
	if err := os.RemoveAll(dataDir); err != nil {
		return "", err
	}
	n, val := 0, 0
	for _, img := range imgs {
		if !img.Done {
			continue
		}
		l, err := readLabels(img.Path)
		if err != nil {
			continue
		}
		split := "train"
		if n%5 == 4 {
			split, val = "val", val+1
		}
		n++
		base := strings.ReplaceAll(strings.TrimPrefix(img.Path, shotsDir+"/"), "/", "_")
		dst := filepath.Join(dataDir, "images", split, base)
		if err := copyFile(img.Path, dst); err != nil {
			return "", err
		}
		var lines []string
		for _, b := range l.Boxes {
			name := b.Class
			if b.Duped {
				name += "_duped"
			}
			i, ok := index[name]
			if !ok {
				continue
			}
			lines = append(lines, fmt.Sprintf("%d %.6f %.6f %.6f %.6f", i, b.X+b.W/2, b.Y+b.H/2, b.W, b.H))
		}
		txt := filepath.Join(dataDir, "labels", split, strings.TrimSuffix(base, filepath.Ext(base))+".txt")
		os.MkdirAll(filepath.Dir(txt), 0o755)
		if err := os.WriteFile(txt, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
			return "", err
		}
	}
	if n < 5 {
		return "", fmt.Errorf("only %d images are marked done; label at least 5 first", n)
	}
	abs, _ := filepath.Abs(dataDir)
	var yaml strings.Builder
	fmt.Fprintf(&yaml, "path: %s\ntrain: images/train\nval: images/val\nnames:\n", filepath.ToSlash(abs))
	for i, name := range names {
		fmt.Fprintf(&yaml, "  %d: %s\n", i, name)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "data.yaml"), []byte(yaml.String()), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("Exported %d images (%d for checking) to %s", n, val, dataDir), nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
