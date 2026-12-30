// Package labelkit has drawing helpers for niimbl plugins written in Go:
// canvases, fonts and text fitting for small 1-bit labels.
package labelkit

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

// NewCanvas returns a white canvas of the label's size.
func NewCanvas(l plugin.Label) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, l.WidthPx, l.HeightPx))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	return img
}

// Builtin fonts, always available.
var builtin = map[string][]byte{
	"regular":   goregular.TTF,
	"bold":      gobold.TTF,
	"mono":      gomono.TTF,
	"mono-bold": gomonobold.TTF,
}

// BuiltinFonts lists the builtin font names with descriptions.
var BuiltinFonts = []plugin.Value{
	{Value: "regular", Help: "Go Regular (builtin)"},
	{Value: "bold", Help: "Go Bold (builtin)"},
	{Value: "mono", Help: "Go Mono (builtin)"},
	{Value: "mono-bold", Help: "Go Mono Bold (builtin)"},
}

func fontDirs() []string {
	dirs := []string{"/usr/share/fonts", "/usr/local/share/fonts", "/Library/Fonts", "/System/Library/Fonts"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"), filepath.Join(home, "Library", "Fonts"))
	}
	return dirs
}

// systemFonts maps font file base names (without extension) to paths.
func systemFonts() map[string]string {
	out := map[string]string{}
	for _, d := range fontDirs() {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if ext != ".ttf" && ext != ".otf" {
				return nil
			}
			name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			if _, ok := out[name]; !ok {
				out[name] = p
			}
			return nil
		})
	}
	return out
}

// CompleteFonts returns builtin and installed font names matching prefix,
// for dynamic shell completion.
func CompleteFonts(prefix string) []plugin.Value {
	var out []plugin.Value
	for _, v := range BuiltinFonts {
		if strings.HasPrefix(v.Value, prefix) {
			out = append(out, v)
		}
	}
	var names []string
	for n := range systemFonts() {
		if strings.HasPrefix(strings.ToLower(n), strings.ToLower(prefix)) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		out = append(out, plugin.Value{Value: n, Help: "installed font"})
	}
	return out
}

// LoadFont loads a builtin font, an installed font by file base name, or
// a .ttf/.otf file path.
func LoadFont(name string) (*opentype.Font, error) {
	if name == "" {
		name = "regular"
	}
	data, ok := builtin[name]
	if !ok {
		path := name
		if _, err := os.Stat(path); err != nil {
			p, found := systemFonts()[name]
			if !found {
				return nil, fmt.Errorf("font %q not found", name)
			}
			path = p
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		data = b
	}
	f, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("font %q: %w", name, err)
	}
	return f, nil
}

// SplitLines turns text arguments into lines. Each argument is one or
// more lines; a literal backslash-n also breaks the line, so
// --text 'foo\nbar' works from any shell.
func SplitLines(args []string) []string {
	var out []string
	for _, a := range args {
		a = strings.ReplaceAll(a, `\n`, "\n")
		out = append(out, strings.Split(a, "\n")...)
	}
	return out
}

// Align is horizontal text alignment.
type Align int

const (
	Left Align = iota
	Center
	Right
)

// ParseAlign parses "left", "center" or "right".
func ParseAlign(s string) Align {
	switch s {
	case "center", "centre":
		return Center
	case "right":
		return Right
	}
	return Left
}

// TextBlock draws lines of text into a box.
type TextBlock struct {
	Lines []string
	Font  *opentype.Font
	Align Align
	// MaxSize caps the font size in pixels; 0 means no cap.
	MaxSize float64
	// LineGap is extra space between lines as a fraction of the size.
	LineGap float64
}

func (t TextBlock) face(size float64) (font.Face, error) {
	return opentype.NewFace(t.Font, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

// measure returns the block's width and height at size.
func (t TextBlock) measure(size float64) (int, int, error) {
	f, err := t.face(size)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	m := f.Metrics()
	lineH := (m.Ascent + m.Descent).Ceil()
	w := 0
	for _, l := range t.Lines {
		w = max(w, font.MeasureString(f, l).Ceil())
	}
	n := len(t.Lines)
	h := n*lineH + int(float64(n-1)*t.LineGap*size)
	return w, h, nil
}

// Fit returns the largest font size (in whole pixels) at which the block
// fits into w x h. It returns 0 if even 6 px does not fit.
func (t TextBlock) Fit(w, h int) (float64, error) {
	lo, hi := 6.0, float64(h)*1.2
	if t.MaxSize > 0 {
		hi = min(hi, t.MaxSize)
	}
	if hi < lo {
		hi = lo
	}
	fits := func(s float64) (bool, error) {
		bw, bh, err := t.measure(s)
		return bw <= w && bh <= h, err
	}
	if ok, err := fits(lo); err != nil || !ok {
		return 0, err
	}
	for hi-lo > 0.5 {
		mid := (lo + hi) / 2
		ok, err := fits(mid)
		if err != nil {
			return 0, err
		}
		if ok {
			lo = mid
		} else {
			hi = mid
		}
	}
	return float64(int(lo)), nil
}

// Draw renders the block at size, vertically centred in box.
func (t TextBlock) Draw(dst draw.Image, box image.Rectangle, size float64) error {
	f, err := t.face(size)
	if err != nil {
		return err
	}
	defer f.Close()
	m := f.Metrics()
	lineH := (m.Ascent + m.Descent).Ceil()
	gap := int(t.LineGap * size)
	n := len(t.Lines)
	total := n*lineH + (n-1)*gap
	y := box.Min.Y + (box.Dy()-total)/2
	d := font.Drawer{Dst: dst, Src: image.NewUniform(color.Black), Face: f}
	for _, l := range t.Lines {
		w := font.MeasureString(f, l).Ceil()
		x := box.Min.X
		switch t.Align {
		case Center:
			x += (box.Dx() - w) / 2
		case Right:
			x += box.Dx() - w
		}
		d.Dot = fixed.P(x, y+m.Ascent.Ceil())
		d.DrawString(l)
		y += lineH + gap
	}
	return nil
}

// Threshold converts img to pure black and white, so anti-aliased text
// prints the same as the preview shows.
func Threshold(img *image.Gray, level uint8) {
	for i, v := range img.Pix {
		if v < level {
			img.Pix[i] = 0
		} else {
			img.Pix[i] = 0xff
		}
	}
}
