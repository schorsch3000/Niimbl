// Command niimbl-text is a niimbl plugin that prints lines of text, sized
// to fill the label.
package main

import (
	"errors"
	"fmt"
	"image"

	"github.com/schorsch3000/Niimbl/pkg/labelkit"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

func main() {
	plugin.Main(plugin.Plugin{
		Manifest: plugin.Manifest{
			Name:        "text",
			Description: "Print lines of text, sized to fill the label",
			Long: `Print lines of text. Each argument is one line; "\n" inside an argument
also starts a new line. The font size is chosen so all lines fit.`,
			Example: `  niimbl print text "Hello" "World"
  niimbl print text 'Line 1\nLine 2' --font bold --align left
  niimbl print text "Fragile" --border --invert`,
			Args: &plugin.Args{Name: "TEXT", Help: "lines of text", Min: 1, Max: -1},
			Flags: []plugin.Flag{
				{Name: "font", Short: "f", Type: plugin.TypeString, Default: "bold", Help: "builtin font, installed font name, or .ttf/.otf path", Complete: plugin.CompleteDynamic},
				{Name: "align", Short: "a", Type: plugin.TypeEnum, Default: "center", Help: "text alignment", Values: []plugin.Value{
					{Value: "left", Help: "align left"}, {Value: "center", Help: "centre lines"}, {Value: "right", Help: "align right"},
				}},
				{Name: "size", Short: "s", Type: plugin.TypeFloat, Help: "maximum font size in px (default: as large as fits)"},
				{Name: "margin", Short: "m", Type: plugin.TypeInt, Default: 4, Help: "margin in px"},
				{Name: "border", Short: "b", Type: plugin.TypeBool, Help: "draw a frame around the label"},
				{Name: "invert", Short: "i", Type: plugin.TypeBool, Help: "white text on black"},
			},
		},
		Complete: func(flag, prefix string) []plugin.Value {
			if flag == "font" {
				return labelkit.CompleteFonts(prefix)
			}
			return nil
		},
		Render: render,
	})
}

func render(req *plugin.RenderRequest) (image.Image, []string, error) {
	lines := labelkit.SplitLines(req.Args)
	if len(lines) == 0 {
		return nil, nil, errors.New("no text given")
	}
	f, err := labelkit.LoadFont(req.String("font"))
	if err != nil {
		return nil, nil, err
	}
	img := labelkit.NewCanvas(req.Label)
	margin := req.Int("margin")
	box := img.Bounds().Inset(margin)
	if req.Bool("border") {
		box = box.Inset(3)
	}
	if box.Empty() {
		return nil, nil, fmt.Errorf("margin %d px leaves no room on a %dx%d px label", margin, img.Bounds().Dx(), img.Bounds().Dy())
	}

	tb := labelkit.TextBlock{Lines: lines, Font: f, Align: labelkit.ParseAlign(req.String("align")), MaxSize: req.Float("size"), LineGap: 0.05}
	size, err := tb.Fit(box.Dx(), box.Dy())
	if err != nil {
		return nil, nil, err
	}
	if size == 0 {
		return nil, nil, fmt.Errorf("text does not fit on a %s label, even at the smallest size", mm(req.Label))
	}
	var warns []string
	if size < 10 {
		warns = append(warns, fmt.Sprintf("font size is only %.0f px and may be hard to read", size))
	}
	if err := tb.Draw(img, box, size); err != nil {
		return nil, nil, err
	}
	labelkit.Threshold(img, 0x80)

	if req.Bool("border") {
		b := img.Bounds().Inset(max(0, margin-2))
		for t := 0; t < 2; t++ {
			r := b.Inset(t)
			for x := r.Min.X; x < r.Max.X; x++ {
				img.Pix[img.PixOffset(x, r.Min.Y)] = 0
				img.Pix[img.PixOffset(x, r.Max.Y-1)] = 0
			}
			for y := r.Min.Y; y < r.Max.Y; y++ {
				img.Pix[img.PixOffset(r.Min.X, y)] = 0
				img.Pix[img.PixOffset(r.Max.X-1, y)] = 0
			}
		}
	}
	if req.Bool("invert") {
		for i, v := range img.Pix {
			img.Pix[i] = 0xff - v
		}
	}
	return img, warns, nil
}

func mm(l plugin.Label) string { return fmt.Sprintf("%gx%g mm", l.WidthMM, l.HeightMM) }
