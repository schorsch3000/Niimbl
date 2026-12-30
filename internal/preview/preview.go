// Package preview shows label images in the terminal.
package preview

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

// Protocols.
const (
	Kitty  = "kitty"
	ITerm  = "iterm"
	Sixel  = "sixel"
	Blocks = "blocks"
	None   = "none"
)

// Protocols lists the valid values for Detect's override.
var Protocols = []string{Kitty, ITerm, Sixel, Blocks, None}

// Detect picks the best protocol for the terminal on out. override, when
// non-empty, wins (NIIMBL_PREVIEW or the config's preview setting).
func Detect(out *os.File, override string) string {
	if override != "" {
		return override
	}
	if !term.IsTerminal(int(out.Fd())) {
		return None
	}
	env := os.Getenv
	tp := env("TERM_PROGRAM")
	switch {
	case env("TMUX") != "" || strings.HasPrefix(env("TERM"), "screen"):
		// graphics need passthrough setup in multiplexers; stay safe
		return Blocks
	case env("KITTY_WINDOW_ID") != "" || env("TERM") == "xterm-kitty" || tp == "ghostty" || env("GHOSTTY_RESOURCES_DIR") != "":
		return Kitty
	case tp == "iTerm.app" || tp == "WezTerm" || env("LC_TERMINAL") == "iTerm2":
		return ITerm
	case env("KONSOLE_VERSION") != "":
		return Kitty
	}
	if supportsSixel(out) {
		return Sixel
	}
	return Blocks
}

// Render returns the image as the printer will print it: 1-bit, black on
// white, scaled up and framed.
func Render(img image.Image, scale int) *image.Paletted {
	b := img.Bounds()
	const border = 2
	w, h := b.Dx()*scale+2*border, b.Dy()*scale+2*border
	pal := color.Palette{color.White, color.Black, color.Gray{0xb0}}
	out := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < border || y < border || x >= w-border || y >= h-border {
				out.SetColorIndex(x, y, 2)
			}
		}
	}
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if !proto.IsBlack(img.At(b.Min.X+x, b.Min.Y+y)) {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					out.SetColorIndex(border+x*scale+dx, border+y*scale+dy, 1)
				}
			}
		}
	}
	return out
}

// Show writes img to out using protocol.
func Show(out *os.File, img image.Image, protocol string) error {
	cols := 80
	if w, _, err := term.GetSize(int(out.Fd())); err == nil && w > 0 {
		cols = w
	}
	bw := bufio.NewWriter(out)
	defer bw.Flush()

	if protocol == Blocks {
		return blocks(bw, img, cols)
	}
	// assume roughly 8 px per terminal column
	scale := max(1, min(4, (cols*8)/max(1, img.Bounds().Dx())))
	pimg := Render(img, scale)
	switch protocol {
	case Kitty:
		return kitty(bw, pimg)
	case ITerm:
		return iterm(bw, pimg)
	case Sixel:
		return sixel(bw, pimg)
	case None:
		return nil
	}
	return fmt.Errorf("unknown preview protocol %q (want one of %s)", protocol, strings.Join(Protocols, ", "))
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func kitty(w io.Writer, img image.Image) error {
	data := base64.StdEncoding.EncodeToString(encodePNG(img))
	const chunk = 4096
	for i := 0; i < len(data); i += chunk {
		end := min(i+chunk, len(data))
		more := 0
		if end < len(data) {
			more = 1
		}
		if i == 0 {
			fmt.Fprintf(w, "\x1b_Ga=T,f=100,q=2,m=%d;%s\x1b\\", more, data[i:end])
		} else {
			fmt.Fprintf(w, "\x1b_Gm=%d;%s\x1b\\", more, data[i:end])
		}
	}
	_, err := fmt.Fprintln(w)
	return err
}

func iterm(w io.Writer, img image.Image) error {
	raw := encodePNG(img)
	_, err := fmt.Fprintf(w, "\x1b]1337;File=inline=1;size=%d;preserveAspectRatio=1:%s\a\n", len(raw), base64.StdEncoding.EncodeToString(raw))
	return err
}

// sixel encodes a paletted image. Sixels are 6 pixel high bands; each
// character encodes one column of a band for one color.
func sixel(w io.Writer, img *image.Paletted) error {
	b := img.Bounds()
	fmt.Fprint(w, "\x1bPq")
	fmt.Fprintf(w, "\"1;1;%d;%d", b.Dx(), b.Dy())
	for i, c := range img.Palette {
		r, g, bl, _ := c.RGBA()
		fmt.Fprintf(w, "#%d;2;%d;%d;%d", i, r*100/0xffff, g*100/0xffff, bl*100/0xffff)
	}
	for y := 0; y < b.Dy(); y += 6 {
		for ci := range img.Palette {
			fmt.Fprintf(w, "#%d", ci)
			run, last := 0, byte(0)
			flush := func() {
				switch {
				case run == 0:
				case run > 3:
					fmt.Fprintf(w, "!%d%c", run, last)
				default:
					fmt.Fprint(w, strings.Repeat(string(last), run))
				}
			}
			for x := 0; x < b.Dx(); x++ {
				var bits byte
				for k := 0; k < 6 && y+k < b.Dy(); k++ {
					if int(img.ColorIndexAt(x, y+k)) == ci {
						bits |= 1 << k
					}
				}
				ch := 63 + bits
				if ch == last {
					run++
					continue
				}
				flush()
				last, run = ch, 1
			}
			flush()
			fmt.Fprint(w, "$") // carriage return within band
		}
		fmt.Fprint(w, "-") // next band
	}
	_, err := fmt.Fprint(w, "\x1b\\\n")
	return err
}

// blocks draws with upper half block characters: each cell shows two
// vertical pixels, foreground for the top one and background for the
// bottom one. Paper is white, ink black, so the preview looks like the
// label on any terminal theme.
func blocks(w io.Writer, img image.Image, cols int) error {
	b := img.Bounds()
	maxW := max(10, cols-2)
	step := (b.Dx() + maxW - 1) / maxW
	if step < 1 {
		step = 1
	}
	// a block is ink when at least a third of its pixels are
	ink := func(x0, y0 int) bool {
		n, black := 0, 0
		for y := y0; y < y0+step && y < b.Dy(); y++ {
			for x := x0; x < x0+step && x < b.Dx(); x++ {
				n++
				if proto.IsBlack(img.At(b.Min.X+x, b.Min.Y+y)) {
					black++
				}
			}
		}
		return n > 0 && black*3 >= n
	}
	color := func(black bool) int {
		if black {
			return 16
		}
		return 231
	}
	cw := (b.Dx() + step - 1) / step
	ch := (b.Dy() + step - 1) / step
	for cy := 0; cy < ch; cy += 2 {
		for cx := 0; cx < cw; cx++ {
			top := ink(cx*step, cy*step)
			bottom := cy+1 < ch && ink(cx*step, (cy+1)*step)
			fmt.Fprintf(w, "\x1b[38;5;%d;48;5;%dm▀", color(top), color(bottom))
		}
		fmt.Fprint(w, "\x1b[0m\n")
	}
	return nil
}
