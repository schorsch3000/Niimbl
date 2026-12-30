package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/schorsch3000/Niimbl/internal/config"
	"github.com/schorsch3000/Niimbl/internal/printer"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

func TestCanvasD110(t *testing.T) {
	info := printer.Info{DPI: 203, Direction: "left", PrintheadPx: 96}
	for _, s := range []string{"40x12", "12x40"} {
		size, _ := config.ParseSize(s)
		l := canvas(size, info)
		if l.WidthPx != 320 || l.HeightPx != 96 || l.WidthMM != 40 || l.HeightMM != 12 {
			t.Errorf("%s: got %+v", s, l)
		}
	}
	// wider than the printhead: capped
	size, _ := config.ParseSize("30x15")
	if l := canvas(size, info); l.HeightPx != 96 || l.WidthPx != 240 {
		t.Errorf("30x15: got %+v", l)
	}
}

func TestCanvasTop(t *testing.T) {
	info := printer.Info{DPI: 203, Direction: "top", PrintheadPx: 384}
	size, _ := config.ParseSize("50x30")
	if l := canvas(size, info); l.WidthPx != 400-16 || l.HeightPx != 240 {
		t.Errorf("got %+v", l)
	}
}

func TestCollectParams(t *testing.T) {
	flags := []plugin.Flag{
		{Name: "data", Type: plugin.TypeString, Required: true},
		{Name: "n", Type: plugin.TypeInt, Default: 3.0},
		{Name: "text", Type: plugin.TypeString, Repeated: true},
		{Name: "ecc", Type: plugin.TypeEnum, Values: []plugin.Value{{Value: "L"}, {Value: "M"}}},
		{Name: "bold", Type: plugin.TypeBool},
	}
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.Var(&typedValue{}, "data", "")
	fs.Var(&typedValue{s: "3", typ: "int"}, "n", "")
	fs.StringArray("text", nil, "")
	fs.Var(&typedValue{}, "ecc", "")
	fs.Bool("bold", false, "")
	if err := fs.Parse([]string{"--data", "x", "--text", "a", "--text", "b,c", "--ecc", "L", "--bold"}); err != nil {
		t.Fatal(err)
	}
	p, err := collectParams(fs, flags)
	if err != nil {
		t.Fatal(err)
	}
	texts := p["text"].([]any)
	if p["data"] != "x" || p["n"] != 3.0 || len(texts) != 2 || texts[1] != "b,c" || p["ecc"] != "L" || p["bold"] != true {
		t.Fatalf("got %#v", p)
	}

	fs2 := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs2.Var(&typedValue{}, "data", "")
	if _, err := collectParams(fs2, flags[:1]); err == nil {
		t.Fatal("missing required flag accepted")
	}
	if _, err := convert(flags[3], "X"); err == nil {
		t.Fatal("invalid enum accepted")
	}
}

func TestSuggestFlags(t *testing.T) {
	parent := &cobra.Command{Use: "print"}
	parent.PersistentFlags().Bool("yes", false, "print without asking")
	cmd := &cobra.Command{Use: "qr"}
	parent.AddCommand(cmd)
	flags := []plugin.Flag{{Name: "ecc"}, {Name: "data", Required: true}, {Name: "text", Repeated: true}}
	cmd.Flags().Var(&typedValue{}, "ecc", "")
	cmd.Flags().Var(&typedValue{}, "data", "")
	cmd.Flags().StringArray("text", nil, "")
	if err := cmd.ParseFlags([]string{"--ecc", "L", "--text", "a"}); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range suggestFlags(cmd, flags) {
		got = append(got, strings.SplitN(c, "\t", 2)[0])
	}
	// required first, set flags dropped except repeatable ones, print flags last
	if strings.Join(got, " ") != "--data --text --yes" {
		t.Fatalf("got %v", got)
	}
}
