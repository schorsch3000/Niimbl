// Package config loads and saves ~/.config/niimbl/config.toml.
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is the user configuration.
type Config struct {
	// DefaultPrinter names the entry in Printers used without --printer.
	DefaultPrinter string `toml:"default_printer,omitempty"`
	// Preview forces a terminal image protocol: kitty, iterm, sixel,
	// blocks or none. Empty means auto-detect.
	Preview string `toml:"preview,omitempty"`
	// LabelLookup enables looking up unknown roll barcodes online.
	// "niimbot" uses NIIMBOT's public label database; empty disables it.
	// Results are saved in Labels, so each barcode is looked up once.
	LabelLookup string `toml:"label_lookup,omitempty"`
	// PluginDirs are searched before the default plugin locations.
	PluginDirs []string           `toml:"plugin_dirs,omitempty"`
	Printers   map[string]Printer `toml:"printers,omitempty"`
	// Labels maps a roll barcode (read from its RFID tag) to a label size
	// such as "40x12".
	Labels map[string]string `toml:"labels,omitempty"`
}

// Printer is a saved printer.
type Printer struct {
	// Address is the Bluetooth MAC address or advertised name, or "fake".
	Address string `toml:"address"`
	// Density overrides the model's default print density.
	Density int `toml:"density,omitzero"`
	// Label is used when the roll size cannot be determined.
	Label string `toml:"label,omitempty"`
}

// Path returns the config file location ($NIIMBL_CONFIG overrides).
func Path() string {
	if p := os.Getenv("NIIMBL_CONFIG"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "niimbl.toml"
	}
	return filepath.Join(dir, "niimbl", "config.toml")
}

// Load reads the config. A missing file yields an empty config.
func Load(path string) (*Config, error) {
	c := &Config{}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		c.init()
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := toml.Decode(string(b), c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c.init()
	return c, nil
}

func (c *Config) init() {
	if c.Printers == nil {
		c.Printers = map[string]Printer{}
	}
	if c.Labels == nil {
		c.Labels = map[string]string{}
	}
}

// Save writes the config atomically.
func (c *Config) Save(path string) error {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(c); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// PrinterNames returns saved printer names, sorted.
func (c *Config) PrinterNames() []string {
	names := make([]string, 0, len(c.Printers))
	for n := range c.Printers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Size is a label size in millimetres, as given by the user: two numbers
// with an "x" between them, in either order.
type Size struct{ A, B float64 }

// ParseSize parses "40x12", "12x40", "40.5x12" or "40*12".
func ParseSize(s string) (Size, error) {
	s = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(strings.ToLower(s), "mm")))
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == 'x' || r == '*' })
	if len(parts) != 2 {
		return Size{}, fmt.Errorf("invalid label size %q, want e.g. 40x12", s)
	}
	a, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	b, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err1 != nil || err2 != nil || a <= 0 || b <= 0 || a > 500 || b > 500 {
		return Size{}, fmt.Errorf("invalid label size %q, want e.g. 40x12", s)
	}
	return Size{a, b}, nil
}

func (s Size) String() string {
	return strconv.FormatFloat(s.A, 'f', -1, 64) + "x" + strconv.FormatFloat(s.B, 'f', -1, 64)
}

// CommonSizes are suggested in shell completion for --label.
var CommonSizes = []string{"40x12", "30x12", "22x12", "50x12", "75x12", "109x12.5", "40x14", "30x14", "30x15", "50x15", "26x15"}
