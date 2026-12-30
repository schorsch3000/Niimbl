// Command niimbl-image is a niimbl plugin that prints an image file,
// scaled to the label and dithered to black and white.
package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"golang.org/x/image/draw"

	"github.com/schorsch3000/Niimbl/pkg/labelkit"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

func main() {
	plugin.Main(plugin.Plugin{
		Manifest: plugin.Manifest{
			Name:        "image",
			Description: "Print an image file (PNG, JPEG, GIF), scaled and dithered",
			Example: `  niimbl print image logo.png
  niimbl print image photo.jpg --fit cover --dither floyd-steinberg`,
			Args: &plugin.Args{Name: "FILE", Help: "image to print", Min: 1, Max: 1, Complete: plugin.CompleteFile, Extensions: []string{"png", "jpg", "jpeg", "gif"}},
			Flags: []plugin.Flag{
				{Name: "fit", Type: plugin.TypeEnum, Default: "contain", Help: "how to scale the image", Values: []plugin.Value{
					{Value: "contain", Help: "fit inside the label, keep aspect ratio"},
					{Value: "cover", Help: "fill the label, keep aspect ratio, crop"},
					{Value: "stretch", Help: "fill the label, ignore aspect ratio"},
					{Value: "none", Help: "no scaling, centred"},
				}},
				{Name: "dither", Type: plugin.TypeEnum, Default: "floyd-steinberg", Help: "black and white conversion", Values: []plugin.Value{
					{Value: "floyd-steinberg", Help: "error diffusion, good for photos"},
					{Value: "threshold", Help: "hard cut-off, good for logos and text"},
				}},
				{Name: "threshold", Type: plugin.TypeInt, Default: 128, Help: "cut-off brightness 0-255 for --dither threshold"},
				{Name: "invert", Short: "i", Type: plugin.TypeBool, Help: "swap black and white"},
				{Name: "rotate", Short: "r", Type: plugin.TypeEnum, Default: "0", Help: "rotate clockwise before scaling", Values: []plugin.Value{
					{Value: "0"}, {Value: "90"}, {Value: "180"}, {Value: "270"},
				}},
			},
		},
		Render: render,
	})
}

func render(req *plugin.RenderRequest) (image.Image, []string, error) {
	f, err := os.Open(req.Args[0])
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", req.Args[0], err)
	}
	src = rotate(src, req.String("rotate"))

	// composite on white first so transparency becomes paper
	sb := src.Bounds()
	flat := image.NewRGBA(image.Rect(0, 0, sb.Dx(), sb.Dy()))
	draw.Draw(flat, flat.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), src, sb.Min, draw.Over)

	dst := labelkit.NewCanvas(req.Label)
	db := dst.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	dw, dh := float64(db.Dx()), float64(db.Dy())
	var r image.Rectangle
	switch req.String("fit") {
	case "stretch":
		r = db
	case "none":
		r = image.Rect(0, 0, sb.Dx(), sb.Dy()).Add(image.Pt((db.Dx()-sb.Dx())/2, (db.Dy()-sb.Dy())/2))
	case "cover":
		s := max(dw/sw, dh/sh)
		w, h := int(sw*s+0.5), int(sh*s+0.5)
		r = image.Rect(0, 0, w, h).Add(image.Pt((db.Dx()-w)/2, (db.Dy()-h)/2))
	default:
		s := min(dw/sw, dh/sh)
		w, h := int(sw*s+0.5), int(sh*s+0.5)
		r = image.Rect(0, 0, w, h).Add(image.Pt((db.Dx()-w)/2, (db.Dy()-h)/2))
	}
	draw.CatmullRom.Scale(dst, r, flat, flat.Bounds(), draw.Src, nil)

	if req.String("dither") == "threshold" {
		labelkit.Threshold(dst, uint8(max(0, min(255, req.Int("threshold")))))
	} else {
		floyd(dst)
	}
	if req.Bool("invert") {
		for i, v := range dst.Pix {
			dst.Pix[i] = 0xff - v
		}
	}
	return dst, nil, nil
}

func rotate(img image.Image, deg string) image.Image {
	b := img.Bounds()
	var out *image.RGBA
	switch deg {
	case "90", "270":
		out = image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	case "180":
		out = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	default:
		return img
	}
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := img.At(b.Min.X+x, b.Min.Y+y)
			switch deg {
			case "90":
				out.Set(b.Dy()-1-y, x, c)
			case "180":
				out.Set(b.Dx()-1-x, b.Dy()-1-y, c)
			case "270":
				out.Set(y, b.Dx()-1-x, c)
			}
		}
	}
	return out
}

// floyd applies Floyd-Steinberg dithering in place.
func floyd(img *image.Gray) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	buf := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			buf[y*w+x] = float64(img.Pix[img.PixOffset(x, y)])
		}
	}
	add := func(x, y int, v float64) {
		if x >= 0 && x < w && y < h {
			buf[y*w+x] += v
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			old := buf[y*w+x]
			nv := 0.0
			if old >= 128 {
				nv = 255
			}
			e := old - nv
			img.Pix[img.PixOffset(x, y)] = uint8(nv)
			add(x+1, y, e*7/16)
			add(x-1, y+1, e*3/16)
			add(x, y+1, e*5/16)
			add(x+1, y+1, e*1/16)
		}
	}
}
