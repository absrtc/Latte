package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HiveSlot     int     `yaml:"hive_slot"`
	MoveSpeed    float64 `yaml:"move_speed"`
	MoveMethod   string  `yaml:"move_method"`
	Fields       []Field `yaml:"fields"`
	Clock        bool    `yaml:"wealth_clock"`
	Sprinkler    string  `yaml:"sprinkler"`
	SprinklerKey int     `yaml:"sprinkler_slot"`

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
    pattern: zigzag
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
`

var Sprinklers = map[string]int{"none": 0, "basic": 1, "silver": 2, "golden": 3, "diamond": 4, "supreme": 1}

type Options struct {
	HiveSlot     int     `json:"hiveSlot"`
	MoveSpeed    float64 `json:"moveSpeed"`
	MoveMethod   string  `json:"moveMethod"`
	Clock        bool    `json:"wealthClock"`
	Sprinkler    string  `json:"sprinkler"`
	SprinklerKey int     `json:"sprinklerSlot"`
}

func (c Config) Options() Options {
	return Options{c.HiveSlot, c.MoveSpeed, c.MoveMethod, c.Clock, c.Sprinkler, c.SprinklerKey}
}

func (c *Config) SetOptions(o Options) {
	c.HiveSlot, c.MoveSpeed, c.MoveMethod, c.Clock, c.Sprinkler, c.SprinklerKey =
		o.HiveSlot, o.MoveSpeed, o.MoveMethod, o.Clock, o.Sprinkler, o.SprinklerKey
}

func Load(path string) (Config, error) {
	var c Config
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
	if c.SprinklerKey == 0 {
		c.SprinklerKey = 1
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
		case f.Distance < 0 || f.Distance > 20:
			return fmt.Errorf("field %d: distance must be 0-20", i+1)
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
		{"move_method", o.MoveMethod, "How to reach the Wealth Clock: cannon, or walk if the cannon isn't unlocked."},
		{"wealth_clock", o.Clock, "Collect the Wealth Clock between trips, once an hour."},
		{"sprinkler", o.Sprinkler, "Your sprinkler (none, basic, silver, golden, diamond or supreme) and the hotbar slot it's in, 1-7."},
		{"sprinkler_slot", o.SprinklerKey, ""},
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
