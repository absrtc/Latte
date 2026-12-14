package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HiveSlot     int             `yaml:"hive_slot"`
	MoveSpeed    float64         `yaml:"move_speed"`
	MoveMethod   string          `yaml:"move_method"`
	HiveBees     int             `yaml:"hive_bees"`
	Fields       []Field         `yaml:"fields"`
	Clock        bool            `yaml:"wealth_clock"`
	ConvertWait  float64         `yaml:"convert_wait"`
	Balloon      string          `yaml:"balloon"`
	BalloonEvery float64         `yaml:"balloon_every"`
	Webhook      string          `yaml:"discord_webhook"`
	Overlay      bool            `yaml:"overlay"`
	Panels       []string        `yaml:"overlay_panels"`
	ReportHourly bool            `yaml:"report_hourly"`
	ReportIssues bool            `yaml:"report_problems"`
	ReportStarts bool            `yaml:"report_start_stop"`
	Sprinkler    string          `yaml:"sprinkler"`
	SprinklerKey int             `yaml:"sprinkler_slot"`
	AIShots      bool            `yaml:"ai_shots"`
	AIShotEvery  float64         `yaml:"ai_shot_every"`
	Hotbar       []Slot          `yaml:"hotbar"`
	Server       string          `yaml:"private_server"`
	Fallback     string          `yaml:"fallback_server"`
	PrivateOnly  bool            `yaml:"private_only"`
	RDPAccount   string          `yaml:"rdp_account"`
	Loot         map[string]bool `yaml:"loot"`
	Kill         map[string]bool `yaml:"kill"`
	KillLoot     bool            `yaml:"kill_loot"`
	RespawnCut   float64         `yaml:"respawn_reduction"`

	OldField   string `yaml:"field,omitempty"`
	OldPattern string `yaml:"pattern,omitempty"`
}

type Field struct {
	Field    string  `yaml:"field" json:"field"`
	Pattern  string  `yaml:"pattern" json:"pattern"`
	Minutes  float64 `yaml:"minutes" json:"minutes"`
	Backpack float64 `yaml:"backpack" json:"backpack"`
	Length   float64 `yaml:"length" json:"length"`
	Width    float64 `yaml:"width" json:"width"`
	Start    string  `yaml:"start" json:"start"`
	Distance float64 `yaml:"distance" json:"distance"`
	InvertFB bool    `yaml:"invert_fb" json:"invertFB"`
	InvertLR bool    `yaml:"invert_lr" json:"invertLR"`
	Rotate   int     `yaml:"rotate" json:"rotate"`
	Shift    bool    `yaml:"shift_lock" json:"shiftLock"`
	Drift    bool    `yaml:"drift_check" json:"driftCheck"`

	AI          bool     `yaml:"ai_gather,omitempty" json:"aiGather"`
	AIMarks     bool     `yaml:"ai_precise_marks,omitempty" json:"aiPreciseMarks"`
	AIPrecision bool     `yaml:"ai_keep_precision,omitempty" json:"aiKeepPrecision"`
	AIBubbles   bool     `yaml:"ai_bubbles,omitempty" json:"aiBubbles"`
	AIDuped     bool     `yaml:"ai_duped_tokens,omitempty" json:"aiDupedTokens"`
	AITokens    []string `yaml:"ai_tokens,omitempty" json:"aiTokens"`
}

type Slot struct {
	Slot  int     `yaml:"slot" json:"slot"`
	Name  string  `yaml:"name" json:"name"`
	Use   string  `yaml:"use" json:"use"`
	Every float64 `yaml:"every" json:"every"`
}

var Bugs = []string{"spider", "ladybugs", "rhino_beetles", "mantis", "scorpions", "werewolf"}

var Uses = []string{"off", "always", "gathering", "start", "hive"}

var Collectables = map[string]float64{
	"honey_dispenser":       1,
	"treat_dispenser":       1,
	"blueberry_dispenser":   4,
	"strawberry_dispenser":  4,
	"coconut_dispenser":     4,
	"royal_jelly_dispenser": 22,
	"glue_dispenser":        22,
	"ant_pass":              2,
	"robo_pass":             22,
	"honeystorm":            4,
	"wreath":                0.5,
	"stockings":             1,
	"feast":                 1.5,
	"gingerbread":           2,
	"snow_machine":          2,
	"rbp_delevel":           3,
	"candles":               4,
	"samovar":               6,
	"lid_art":               8,
	"gummy_beacon":          8,
}

var PatternLocks = map[string]Field{
	"kettle":        {Start: "nw", Distance: 7, Rotate: 4, Shift: true},
	"tide_shift":    {Start: "nw", Distance: 7, Rotate: -4, Shift: true},
	"pine_drift":    {Start: "nw", Distance: 7, Rotate: 4, Shift: true},
	"pine_skirt":    {Start: "nw", Distance: 7},
	"star_berry":    {Start: "n", Distance: 1},
	"smart_atk":     {Start: "nw", Distance: 5, Rotate: -2},
	"hot_fox":       {Start: "ne", Distance: 7, Rotate: -4},
	"bambootique":   {Start: "s", Distance: 5, Rotate: 4, Shift: true},
	"tropical_bear": {Start: "center", Rotate: -2, Shift: true},
	"pump_the_best": {Start: "ne", Distance: 10, Rotate: 4},
	"spiky_seagull": {Start: "nw", Distance: 8, Rotate: 2, Shift: true},
	"super_clustr":  {Start: "ne", Distance: 1, Rotate: -4},
}

func (f Field) Locked() Field {
	if l, ok := PatternLocks[f.Pattern]; ok {
		f.Start, f.Distance, f.Rotate, f.Shift = l.Start, l.Distance, l.Rotate, l.Shift
		f.InvertFB, f.InvertLR = l.InvertFB, l.InvertLR
	}
	return f
}

var Seasonal = map[string]bool{
	"wreath": true, "stockings": true, "feast": true, "gingerbread": true, "snow_machine": true,
	"rbp_delevel": true, "candles": true, "samovar": true, "lid_art": true, "gummy_beacon": true,
}

var Starts = map[string][]string{
	"center": nil,
	"n":      {"fwd"},
	"ne":     {"fwd", "right"},
	"e":      {"right"},
	"se":     {"back", "right"},
	"s":      {"back"},
	"sw":     {"back", "left"},
	"w":      {"left"},
	"nw":     {"fwd", "left"},
}

func (f Field) withDefaults() Field {
	switch f.Pattern {
	case "intelli":
		f.Pattern = "kettle"
	case "zigzag", "spiral", "squares", "star":
		f.Pattern = "snake"
	}
	if f.Backpack == 0 {
		f.Backpack = 95
	}
	if f.Length == 0 {
		f.Length = 8
	}
	if f.Width == 0 {
		f.Width = 4
	}
	if f.Start == "" {
		f.Start = "center"
	}
	return f
}

const defaults = `# Your hive, 1-6. Facing the hives, slot 1 is furthest right.
hive_slot: 1
# Your Movement Speed stat with no haste or other temporary buffs.
move_speed: 28
# How to reach the Wealth Clock: cannon, or walk if the cannon isn't unlocked.
move_method: cannon
# Fields gathered in turn, set from the Gather tab. Each walks scripts/paths/hive_to_<field>.lua
# there and <field>_to_hive.lua back. minutes 0 means stay there for good.
fields:
  - field: sunflower
    pattern: snake
    minutes: 0
    backpack: 95
    length: 8
    width: 4
    start: center
# Collect the Wealth Clock between trips, once an hour.
wealth_clock: true
# Your sprinkler (none, basic, silver, golden, diamond or supreme) and the hotbar slot it's in, 1-7.
sprinkler: none
sprinkler_slot: 1
# Save a screenshot every ai_shot_every seconds while running, to ai_shots/, for training Latte's AI.
ai_shots: false
ai_shot_every: 5
`

var Sprinklers = map[string]int{"none": 0, "basic": 1, "silver": 2, "golden": 3, "diamond": 4, "supreme": 1}

type Options struct {
	HiveSlot     int             `json:"hiveSlot"`
	MoveSpeed    float64         `json:"moveSpeed"`
	MoveMethod   string          `json:"moveMethod"`
	HiveBees     int             `json:"hiveBees"`
	Clock        bool            `json:"wealthClock"`
	ConvertWait  float64         `json:"convertWait"`
	Balloon      string          `json:"balloon"`
	BalloonEvery float64         `json:"balloonEvery"`
	Webhook      string          `json:"discordWebhook"`
	Overlay      bool            `json:"overlay"`
	Panels       []string        `json:"overlayPanels"`
	ReportHourly bool            `json:"reportHourly"`
	ReportIssues bool            `json:"reportProblems"`
	ReportStarts bool            `json:"reportStartStop"`
	Sprinkler    string          `json:"sprinkler"`
	SprinklerKey int             `json:"sprinklerSlot"`
	AIShots      bool            `json:"aiShots"`
	AIShotEvery  float64         `json:"aiShotEvery"`
	Hotbar       []Slot          `json:"hotbar"`
	Server       string          `json:"privateServer"`
	Fallback     string          `json:"fallbackServer"`
	PrivateOnly  bool            `json:"privateOnly"`
	RDPAccount   string          `json:"rdpAccount"`
	Loot         map[string]bool `json:"loot"`
	Kill         map[string]bool `json:"kill"`
	KillLoot     bool            `json:"killLoot"`
	RespawnCut   float64         `json:"respawnCut"`
}

func (c Config) Options() Options {
	return Options{
		HiveSlot: c.HiveSlot, MoveSpeed: c.MoveSpeed, MoveMethod: c.MoveMethod, HiveBees: c.HiveBees, Clock: c.Clock,
		Sprinkler: c.Sprinkler, SprinklerKey: c.SprinklerKey, AIShots: c.AIShots, AIShotEvery: c.AIShotEvery,
		Hotbar: c.Hotbar, Server: c.Server, Fallback: c.Fallback, PrivateOnly: c.PrivateOnly, Loot: c.Loot,
		Kill: c.Kill, KillLoot: c.KillLoot, RespawnCut: c.RespawnCut, RDPAccount: c.RDPAccount,
		ConvertWait: c.ConvertWait, Balloon: c.Balloon, BalloonEvery: c.BalloonEvery,
		Webhook: c.Webhook, ReportHourly: c.ReportHourly, ReportIssues: c.ReportIssues, ReportStarts: c.ReportStarts,
		Overlay: c.Overlay, Panels: c.Panels,
	}
}

func (c *Config) SetOptions(o Options) {
	c.HiveSlot, c.MoveSpeed, c.MoveMethod, c.HiveBees, c.Clock = o.HiveSlot, o.MoveSpeed, o.MoveMethod, o.HiveBees, o.Clock
	c.Sprinkler, c.SprinklerKey, c.AIShots, c.AIShotEvery = o.Sprinkler, o.SprinklerKey, o.AIShots, o.AIShotEvery
	c.Hotbar, c.Server, c.Fallback, c.PrivateOnly, c.Loot = fullHotbar(o.Hotbar), o.Server, o.Fallback, o.PrivateOnly, o.Loot
	c.Kill, c.KillLoot, c.RespawnCut, c.RDPAccount = o.Kill, o.KillLoot, o.RespawnCut, o.RDPAccount
	c.ConvertWait, c.Balloon, c.BalloonEvery = o.ConvertWait, o.Balloon, o.BalloonEvery
	c.Webhook, c.ReportHourly, c.ReportIssues, c.ReportStarts = strings.TrimSpace(o.Webhook), o.ReportHourly, o.ReportIssues, o.ReportStarts
	c.Overlay, c.Panels = o.Overlay, o.Panels
}

func fullHotbar(slots []Slot) []Slot {
	out := make([]Slot, 7)
	for i := range out {
		out[i] = Slot{Slot: i + 1, Use: "off", Every: 10}
	}
	for _, s := range slots {
		if s.Slot >= 1 && s.Slot <= 7 {
			if s.Use == "" {
				s.Use = "off"
			}
			if s.Every == 0 {
				s.Every = 10
			}
			out[s.Slot-1] = s
		}
	}
	return out
}

var Balloons = []string{"never", "every", "always"}

var OverlayPanels = []string{"status", "stats", "collect"}

func Load(path string) (Config, error) {
	c := Config{ConvertWait: 20, Balloon: "always", BalloonEvery: 30, ReportHourly: true, ReportIssues: true, ReportStarts: true, Panels: []string{"status"}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = []byte(defaults)
		err = os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		return c, err
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if c.Sprinkler == "" {
		c.Sprinkler = "none"
	}
	if c.AIShotEvery == 0 {
		c.AIShotEvery = 5
	}
	if c.SprinklerKey == 0 {
		c.SprinklerKey = 1
	}
	if c.HiveBees == 0 {
		c.HiveBees = 50
	}
	c.Hotbar = fullHotbar(c.Hotbar)
	if c.Loot == nil {
		c.Loot = map[string]bool{}
	}
	if c.Kill == nil {
		c.Kill = map[string]bool{}
	}
	if len(c.Fields) == 0 && c.OldField != "" {
		c.Fields = []Field{{Field: c.OldField, Pattern: c.OldPattern}}
	}
	for i := range c.Fields {
		c.Fields[i] = c.Fields[i].withDefaults()
	}
	return c, c.Validate()
}

func (c Config) Validate() error {
	switch {
	case c.HiveSlot < 1 || c.HiveSlot > 6:
		return errors.New("hive_slot must be 1-6")
	case c.MoveSpeed < 10 || c.MoveSpeed > 100:
		return errors.New("move_speed should be your in-game Movement Speed stat, e.g. 28")
	case c.MoveMethod != "cannon" && c.MoveMethod != "walk":
		return errors.New(`move_method must be "cannon" or "walk"`)
	case c.SprinklerKey < 1 || c.SprinklerKey > 7:
		return errors.New("sprinkler_slot must be 1-7")
	case c.HiveBees < 1 || c.HiveBees > 50:
		return errors.New("hive_bees must be 1-50")
	case c.AIShotEvery < 1 || c.AIShotEvery > 60:
		return errors.New("ai_shot_every must be 1-60 seconds")
	case c.ConvertWait < 0 || c.ConvertWait > 120:
		return errors.New("convert_wait must be 0-120 seconds")
	case !slices.Contains(Balloons, c.Balloon):
		return fmt.Errorf("balloon must be one of %v", Balloons)
	case c.BalloonEvery < 1 || c.BalloonEvery > 600:
		return errors.New("balloon_every must be 1-600 minutes")
	case c.Webhook != "" && !IsWebhook(c.Webhook):
		return errors.New("discord_webhook must be a Discord webhook link, like https://discord.com/api/webhooks/...")
	}
	for _, h := range c.Hotbar {
		if !slices.Contains(Uses, h.Use) {
			return fmt.Errorf("hotbar slot %d: use must be one of %v", h.Slot, Uses)
		}
		if h.Every < 0.1 || h.Every > 1440 {
			return fmt.Errorf("hotbar slot %d: every must be 0.1-1440 minutes", h.Slot)
		}
	}
	for _, link := range []string{c.Server, c.Fallback} {
		if _, err := JoinLink(link); link != "" && err != nil {
			return err
		}
	}
	if c.RespawnCut < 0 || c.RespawnCut > 50 {
		return errors.New("respawn_reduction must be 0-50%")
	}
	for _, p := range c.Panels {
		if !slices.Contains(OverlayPanels, p) {
			return fmt.Errorf("overlay_panels: unknown panel %q (have %v)", p, OverlayPanels)
		}
	}
	for k := range c.Kill {
		if !slices.Contains(Bugs, k) {
			return fmt.Errorf("kill: unknown bug %q", k)
		}
	}
	for k := range c.Loot {
		if _, ok := Collectables[k]; !ok {
			return fmt.Errorf("loot: unknown collectable %q", k)
		}
	}
	if _, ok := Sprinklers[c.Sprinkler]; !ok {
		return errors.New("sprinkler must be none, basic, silver, golden, diamond or supreme")
	}
	return ValidateFields(c.Fields)
}

func ValidateFields(fields []Field) error {
	for i, f := range fields {
		switch {
		case f.Field == "" || f.Pattern == "":
			return fmt.Errorf("field %d needs a field and a pattern", i+1)
		case f.Minutes < 0:
			return fmt.Errorf("field %d: minutes can't be negative", i+1)
		case f.Backpack < 10 || f.Backpack > 100:
			return fmt.Errorf("field %d: backpack must be 10-100%%", i+1)
		case f.Length < 1 || f.Length > 30 || f.Width < 1 || f.Width > 10:
			return fmt.Errorf("field %d: length must be 1-30 and width 1-10", i+1)
		case f.Distance < 0 || f.Distance > 10:
			return fmt.Errorf("field %d: distance must be 0-10", i+1)
		case f.Rotate < -4 || f.Rotate > 4:
			return fmt.Errorf("field %d: rotate must be -4 to 4", i+1)
		}
		if _, ok := Starts[f.Start]; !ok {
			return fmt.Errorf("field %d: start %q isn't one of center, n, ne, e, se, s, sw, w, nw", i+1, f.Start)
		}
	}
	return nil
}

func SaveFields(path string, fields []Field) error {
	fields = append([]Field(nil), fields...)
	for i := range fields {
		fields[i] = fields[i].withDefaults()
	}
	if err := ValidateFields(fields); err != nil {
		return err
	}
	return save(path, []setting{{"fields", fields, "Fields gathered in turn, set from the Gather tab. minutes 0 means stay there for good."}})
}

func SaveOptions(path string, o Options) error {
	c, err := Load(path)
	if err != nil {
		return err
	}
	c.SetOptions(o)
	if err := c.Validate(); err != nil {
		return err
	}
	return save(path, []setting{
		{"hive_slot", o.HiveSlot, "Your hive, 1-6. Facing the hives, slot 1 is furthest right."},
		{"move_speed", o.MoveSpeed, "Your Movement Speed stat with no haste or other temporary buffs."},
		{"move_method", o.MoveMethod, "How to get around: cannon, or walk if the cannon isn't unlocked."},
		{"hive_bees", o.HiveBees, "How many bees you have. Routes skip the 25 and 35 bee gates and the yellow cannon when you have too few."},
		{"wealth_clock", o.Clock, "Collect the Wealth Clock between trips, once an hour."},
		{"convert_wait", o.ConvertWait, "Seconds to stay at the hive after the bag is empty, so the last honey goes in."},
		{"balloon", o.Balloon, "When to wait for the hive balloon to convert too: never, every (balloon_every minutes) or always (after every trip)."},
		{"balloon_every", o.BalloonEvery, ""},
		{"discord_webhook", c.Webhook, "A Discord webhook to post reports to: start and stop, problems as they happen, and an hourly summary."},
		{"report_hourly", o.ReportHourly, ""},
		{"report_problems", o.ReportIssues, ""},
		{"report_start_stop", o.ReportStarts, ""},
		{"overlay", o.Overlay, "Show the overlay windows on top of Roblox (or the Remote Desktop window): status, stats and collect. They never take focus away from Roblox."},
		{"overlay_panels", c.Panels, ""},
		{"sprinkler", o.Sprinkler, "Your sprinkler (none, basic, silver, golden, diamond or supreme) and the hotbar slot it's in, 1-7."},
		{"sprinkler_slot", o.SprinklerKey, ""},
		{"ai_shots", o.AIShots, "Save a screenshot every ai_shot_every seconds while running, to ai_shots/, for training Latte's AI."},
		{"ai_shot_every", o.AIShotEvery, ""},
		{"hotbar", c.Hotbar, "When to press each hotbar slot: off, always, gathering, start (on reaching the field) or hive, at most every N minutes."},
		{"private_server", o.Server, "Your private server link, and a fallback. Latte rejoins these after a disconnect, then a public server unless private_only."},
		{"fallback_server", o.Fallback, ""},
		{"private_only", o.PrivateOnly, ""},
		{"loot", c.Loot, "Collectables to grab between trips, each when its cooldown is up."},
		{"kill", c.Kill, "Bug runs between trips: spider, ladybugs, rhino_beetles, mantis, scorpions, werewolf."},
		{"kill_loot", c.KillLoot, "Walk over the field after a kill to pick up its loot."},
		{"respawn_reduction", c.RespawnCut, "Your Monster Respawn Time reduction in %, from stickers and amulets."},
		{"rdp_account", c.RDPAccount, "The Windows account Latte opens in Remote Desktop to run the macro. Its password is in Windows Credential Manager, not here."},
	})
}

type setting struct {
	key     string
	value   any
	comment string
}

func save(path string, settings []setting) error {
	if _, err := Load(path); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	root := doc.Content[0]
	for _, st := range settings {
		var val yaml.Node
		if err := val.Encode(st.value); err != nil {
			return err
		}
		if !replace(root, st.key, &val) {
			key := &yaml.Node{Kind: yaml.ScalarNode, Value: st.key}
			if st.comment != "" {
				key.HeadComment = "# " + st.comment
			}
			root.Content = append(root.Content, key, &val)
		}
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func replace(root *yaml.Node, key string, val *yaml.Node) bool {
	done := false
	kept := root.Content[:0:0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		switch {
		case k.Value == key:
			v, done = val, true
		case key == "fields" && k.Value == "pattern":
			continue
		case key == "fields" && k.Value == "field":
			if hasKey(root, "fields") {
				continue
			}
			k = &yaml.Node{Kind: yaml.ScalarNode, Value: "fields", HeadComment: "# Fields gathered in turn, set from the Gather tab. minutes 0 means stay there for good."}
			v, done = val, true
		}
		kept = append(kept, k, v)
	}
	root.Content = kept
	return done
}

func hasKey(root *yaml.Node, key string) bool {
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == key {
			return true
		}
	}
	return false
}

const PlaceID = "1537690962"

var (
	linkCode  = regexp.MustCompile(`(?i)privateServerLinkCode=([a-z0-9]+)`)
	shareCode = regexp.MustCompile(`(?i)share\?code=([a-z0-9]+)&type=Server`)
)

func JoinLink(server string) (string, error) {
	if server == "" {
		return "roblox://placeId=" + PlaceID, nil
	}
	if m := linkCode.FindStringSubmatch(server); m != nil {
		return "roblox://placeId=" + PlaceID + "&linkCode=" + m[1], nil
	}
	if m := shareCode.FindStringSubmatch(server); m != nil {
		return "roblox://navigation/share_links?code=" + m[1] + "&type=Server", nil
	}
	return "", fmt.Errorf("%q isn't a private server link: copy it from the server's settings in Roblox", server)
}

func IsWebhook(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || !strings.HasPrefix(u.Path, "/api/webhooks/") {
		return false
	}
	switch u.Host {
	case "discord.com", "discordapp.com", "ptb.discord.com", "canary.discord.com":
		return true
	}
	return false
}
