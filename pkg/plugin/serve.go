package plugin

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
)

// Plugin implements a niimbl plugin in Go. Use it with Main.
type Plugin struct {
	Manifest Manifest
	// Render draws the label. Returned warnings are shown to the user.
	Render func(req *RenderRequest) (img image.Image, warnings []string, err error)
	// Complete answers dynamic completions. Optional.
	Complete func(flag, prefix string) []Value
}

// Main runs the plugin protocol on os.Args, stdin and stdout and exits.
func Main(p Plugin) {
	os.Exit(run(p, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(p Plugin, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if p.Manifest.Protocol == 0 {
		p.Manifest.Protocol = ProtocolVersion
	}
	if len(args) == 0 {
		fmt.Fprintf(stderr, "niimbl-%s is a niimbl plugin; use: niimbl print %s --help\n", p.Manifest.Name, p.Manifest.Name)
		return 2
	}
	enc := json.NewEncoder(stdout)
	switch args[0] {
	case "describe":
		if err := enc.Encode(p.Manifest); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	case "complete":
		var flag, prefix string
		if len(args) > 1 {
			flag = args[1]
		}
		if len(args) > 2 {
			prefix = args[2]
		}
		vals := []Value{}
		if p.Complete != nil {
			vals = append(vals, p.Complete(flag, prefix)...)
		}
		_ = enc.Encode(vals)
	case "render":
		var req RenderRequest
		if err := json.NewDecoder(stdin).Decode(&req); err != nil {
			_ = enc.Encode(RenderResponse{Status: StatusError, Message: "invalid request: " + err.Error()})
			return 1
		}
		img, warns, err := p.Render(&req)
		if err != nil {
			_ = enc.Encode(RenderResponse{Status: StatusError, Message: err.Error(), Warnings: warns})
			return 0
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			_ = enc.Encode(RenderResponse{Status: StatusError, Message: "encode png: " + err.Error()})
			return 1
		}
		_ = enc.Encode(RenderResponse{Status: StatusOK, Warnings: warns, Image: base64.StdEncoding.EncodeToString(buf.Bytes())})
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return 2
	}
	return 0
}

// Param accessors. They return the zero value when the parameter is absent
// or has another type.

func (r *RenderRequest) String(name string) string {
	s, _ := r.Params[name].(string)
	return s
}

func (r *RenderRequest) Int(name string) int {
	f, _ := r.Params[name].(float64)
	return int(f)
}

func (r *RenderRequest) Float(name string) float64 {
	f, _ := r.Params[name].(float64)
	return f
}

func (r *RenderRequest) Bool(name string) bool {
	b, _ := r.Params[name].(bool)
	return b
}

func (r *RenderRequest) Has(name string) bool {
	_, ok := r.Params[name]
	return ok
}

// Strings returns a repeated string parameter.
func (r *RenderRequest) Strings(name string) []string {
	switch v := r.Params[name].(type) {
	case []any:
		out := make([]string, 0, len(v))
		for _, x := range v {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return v
	case string:
		return []string{v}
	}
	return nil
}
