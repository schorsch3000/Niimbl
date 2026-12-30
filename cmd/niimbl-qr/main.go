// Command niimbl-qr is a niimbl plugin that prints a QR code with optional
// text next to it.
package main

import (
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/schorsch3000/Niimbl/pkg/labelkit"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

func main() {
	plugin.Main(plugin.Plugin{
		Manifest: plugin.Manifest{
			Name:        "qr",
			Description: "Print a QR code, optionally with text beside it",
			Long: `Print a QR code, as large as the label height allows, with optional
lines of text beside it. Each --text is one line; "\n" also breaks lines.

By default the code uses the lowest error correction (L) and the smallest
QR version that holds the data, and is stretched to fill the label height,
so modules are as large as possible. --upper switches URLs to QR's compact
uppercase mode, which can drop the code to a smaller version.`,
			Example: `  niimbl print qr --data https://example.com
  niimbl print qr --data https://example.com --upper
  niimbl print qr --data https://example.com --text "Shelf 3" --text "Box 12"
  niimbl print qr -D 'WIFI:S:home;T:WPA;P:secret;;' -t 'Wi-Fi\nhome' --qr-side right`,
			Flags: []plugin.Flag{
				{Name: "data", Short: "D", Type: plugin.TypeString, Required: true, Help: "content to encode"},
				{Name: "text", Short: "t", Type: plugin.TypeString, Repeated: true, Help: "line of text beside the code"},
				{Name: "ecc", Short: "e", Type: plugin.TypeEnum, Default: "L", Help: "error correction level", Values: []plugin.Value{
					{Value: "L", Help: "7% recovery, smallest code"},
					{Value: "M", Help: "15% recovery"},
					{Value: "Q", Help: "25% recovery"},
					{Value: "H", Help: "30% recovery, largest code"},
				}},
				{Name: "qr-side", Type: plugin.TypeEnum, Default: "left", Help: "where the code goes when there is text", Values: []plugin.Value{
					{Value: "left", Help: "code left, text right"}, {Value: "right", Help: "text left, code right"},
				}},
				{Name: "font", Short: "f", Type: plugin.TypeString, Default: "regular", Help: "builtin font, installed font name, or .ttf/.otf path", Complete: plugin.CompleteDynamic},
				{Name: "align", Short: "a", Type: plugin.TypeEnum, Default: "left", Help: "text alignment", Values: []plugin.Value{
					{Value: "left"}, {Value: "center"}, {Value: "right"},
				}},
				{Name: "margin", Short: "m", Type: plugin.TypeInt, Default: 0, Help: "margin around the code in px (the label edge already acts as quiet zone)"},
				{Name: "scale", Type: plugin.TypeEnum, Default: "fill", Help: "module sizing", Values: []plugin.Value{
					{Value: "fill", Help: "fill the label height; modules may differ by 1 px"},
					{Value: "integer", Help: "equal whole-pixel modules; code may be smaller"},
				}},
				{Name: "upper", Short: "U", Type: plugin.TypeBool, Help: "uppercase the data for QR's compact alphanumeric mode (only where case does not matter, e.g. HTTPS://EXAMPLE.COM)"},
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

var levels = map[string]qrcode.RecoveryLevel{"L": qrcode.Low, "M": qrcode.Medium, "Q": qrcode.High, "H": qrcode.Highest}

// alnum is QR's alphanumeric mode character set.
const alnum = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"

func fitsAlnum(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune(alnum, r) {
			return false
		}
	}
	return true
}

func render(req *plugin.RenderRequest) (image.Image, []string, error) {
	data := req.String("data")
	if data == "" {
		return nil, nil, errors.New("--data is empty")
	}
	level := levels[req.String("ecc")]
	if req.Bool("upper") {
		data = strings.ToUpper(data)
	}
	q, err := qrcode.New(data, level)
	if err != nil {
		return nil, nil, err
	}
	var warns []string
	if up := strings.ToUpper(data); up != data && fitsAlnum(up) {
		if q2, err := qrcode.New(up, level); err == nil && q2.VersionNumber < q.VersionNumber {
			warns = append(warns, fmt.Sprintf("--upper would shrink the code from version %d to %d (bigger modules), if case does not matter for this data", q.VersionNumber, q2.VersionNumber))
		}
	}
	q.DisableBorder = true
	bits := q.Bitmap()
	n := len(bits)

	img := labelkit.NewCanvas(req.Label)
	b := img.Bounds()
	margin := req.Int("margin")
	lines := labelkit.SplitLines(req.Strings("text"))
	avail := min(b.Dy(), b.Dx()) - 2*margin
	if avail < n {
		return nil, nil, fmt.Errorf("QR code needs %d px, label has %d px; shorten --data", n+2*margin, min(b.Dy(), b.Dx()))
	}
	size := avail
	if req.String("scale") == "integer" {
		size = avail / n * n
	}
	modPx := float64(size) / float64(n)
	if modPx < 2 {
		warns = append(warns, fmt.Sprintf("QR modules are only %.1f px; the code may not scan reliably, shorten --data", modPx))
	}
	fmt.Fprintf(os.Stderr, "qr: version %d (%dx%d modules), %.1f px per module\n", q.VersionNumber, n, n, modPx)

	// code position
	y0 := (b.Dy() - size) / 2
	x0 := (b.Dx() - size) / 2
	right := req.String("qr-side") == "right"
	if len(lines) > 0 {
		x0 = margin
		if right {
			x0 = b.Dx() - margin - size
		}
	}
	// module i spans [edge(i), edge(i+1)); with --scale fill some modules
	// are one pixel wider than others
	edge := func(i int) int { return int(math.Round(float64(i) * float64(size) / float64(n))) }
	for y, row := range bits {
		for x, on := range row {
			if !on {
				continue
			}
			for py := y0 + edge(y); py < y0+edge(y+1); py++ {
				for px := x0 + edge(x); px < x0+edge(x+1); px++ {
					img.Pix[img.PixOffset(px, py)] = 0
				}
			}
		}
	}

	if len(lines) > 0 {
		f, err := labelkit.LoadFont(req.String("font"))
		if err != nil {
			return nil, nil, err
		}
		// keep about two modules of quiet zone between code and text
		gap := max(4, int(math.Ceil(modPx*2)))
		box := image.Rect(x0+size+gap, margin, b.Dx()-margin, b.Dy()-margin)
		if right {
			box = image.Rect(margin, margin, x0-gap, b.Dy()-margin)
		}
		if box.Dx() < 10 {
			return nil, nil, errors.New("no room for text next to the QR code; use a longer label")
		}
		tb := labelkit.TextBlock{Lines: lines, Font: f, Align: labelkit.ParseAlign(req.String("align")), LineGap: 0.05}
		fs, err := tb.Fit(box.Dx(), box.Dy())
		if err != nil {
			return nil, nil, err
		}
		if fs == 0 {
			return nil, nil, errors.New("text does not fit next to the QR code; use fewer or shorter lines")
		}
		if fs < 10 {
			warns = append(warns, fmt.Sprintf("text size is only %.0f px and may be hard to read", fs))
		}
		if err := tb.Draw(img, box, fs); err != nil {
			return nil, nil, err
		}
		labelkit.Threshold(img, 0x80)
	}
	return img, warns, nil
}
