package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"

	"github.com/schorsch3000/Niimbl/internal/config"
	"github.com/schorsch3000/Niimbl/internal/plugins"
	"github.com/schorsch3000/Niimbl/internal/preview"
	"github.com/schorsch3000/Niimbl/internal/printer"
	"github.com/schorsch3000/Niimbl/internal/proto"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

// printOpts are niimbl's own flags on every "print <plugin>" command.
type printOpts struct {
	printer   string
	label     string
	copies    int
	density   int
	yes       bool
	dryRun    bool
	output    string
	noPreview bool
	preview   string
}

// reserved flag names; plugin flags with these names are ignored.
var reservedFlags = []string{"printer", "label", "copies", "density", "yes", "dry-run", "output", "no-preview", "preview", "help", "config", "verbose", "trace", "timeout"}
var reservedShort = []string{"p", "l", "n", "d", "y", "o", "h", "v"}

func (a *app) printCmd() *cobra.Command {
	o := &printOpts{}
	cmd := &cobra.Command{
		Use:   "print PLUGIN [flags]",
		Short: "Render a label with a plugin and print it",
		Long: `Render a label with a plugin and print it.

niimbl connects to the printer, works out the label size, passes printer
state and your flags to the plugin, shows the result and asks before
printing.

Each plugin adds its own flags; see "niimbl print PLUGIN --help".`,
		Example: `  niimbl print qr --data https://example.com --text "Shelf 3"
  niimbl print text "Hello" "World" --yes
  niimbl print qr --data foo --label 40x12 --dry-run`,
		Args: cobra.NoArgs,
	}
	f := cmd.PersistentFlags()
	f.StringVarP(&o.printer, "printer", "p", "", "printer name or address (default from config)")
	f.StringVarP(&o.label, "label", "l", "", "label size in mm, e.g. 40x12 (default: detect from roll)")
	f.IntVarP(&o.copies, "copies", "n", 1, "number of copies")
	f.IntVarP(&o.density, "density", "d", 0, "print density (default from printer config or model)")
	f.BoolVarP(&o.yes, "yes", "y", false, "print without asking")
	f.BoolVar(&o.dryRun, "dry-run", false, "render and preview, but do not print")
	f.StringVarP(&o.output, "output", "o", "", "write the rendered PNG to a file instead of printing")
	f.BoolVar(&o.noPreview, "no-preview", false, "do not show the image in the terminal")
	f.StringVar(&o.preview, "preview", "", "terminal image protocol: "+strings.Join(preview.Protocols, ", ")+" (default: detect)")
	_ = cmd.RegisterFlagCompletionFunc("printer", a.completePrinters)
	_ = cmd.RegisterFlagCompletionFunc("label", a.completeLabelSizes)
	_ = cmd.RegisterFlagCompletionFunc("preview", cobra.FixedCompletions(preview.Protocols, cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("density", cobra.FixedCompletions([]string{"1", "2", "3", "4", "5"}, cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("copies", cobra.NoFileCompletions)
	_ = cmd.MarkPersistentFlagFilename("output", "png")

	// Plugin subcommands are built from manifests. The config is not loaded
	// yet (flags are not parsed), so plugin_dirs are read early here.
	a.addPluginCommands(cmd, o)
	return cmd
}

func (a *app) pluginDirs() []string {
	var extra []string
	if cfg, err := config.Load(configPathFromArgs()); err == nil {
		home, _ := os.UserHomeDir()
		for _, d := range cfg.PluginDirs {
			if rest, ok := strings.CutPrefix(d, "~/"); ok && home != "" {
				d = filepath.Join(home, rest)
			}
			extra = append(extra, d)
		}
	}
	if d := os.Getenv("NIIMBL_PLUGIN_PATH"); d != "" {
		extra = append(strings.Split(d, string(os.PathListSeparator)), extra...)
	}
	return plugins.Dirs(extra)
}

// configPathFromArgs finds --config before cobra parses flags.
func configPathFromArgs() string {
	args := os.Args[1:]
	for i, arg := range args {
		if v, ok := strings.CutPrefix(arg, "--config="); ok {
			return v
		}
		if arg == "--config" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return config.Path()
}

func (a *app) addPluginCommands(parent *cobra.Command, o *printOpts) {
	a.cache = plugins.OpenCache(plugins.CacheFile())
	for _, p := range plugins.Discover(a.pluginDirs()) {
		m, err := a.cache.Manifest(context.Background(), p)
		if err != nil {
			parent.AddCommand(&cobra.Command{
				Use:   p.Name,
				Short: "(broken plugin: " + err.Error() + ")",
				RunE:  func(*cobra.Command, []string) error { return err },
			})
			continue
		}
		parent.AddCommand(a.pluginCmd(p, m, o))
	}
}

func (a *app) pluginCmd(p plugins.Plugin, m *plugin.Manifest, o *printOpts) *cobra.Command {
	use := p.Name
	if m.Args != nil {
		name := m.Args.Name
		if name == "" {
			name = "ARG"
		}
		switch {
		case m.Args.Max == 1:
			use += " " + name
		default:
			use += " " + name + "..."
		}
		if m.Args.Min == 0 {
			use = p.Name + " [" + strings.TrimPrefix(use, p.Name+" ") + "]"
		}
	}
	long := m.Long
	if long == "" {
		long = m.Description
	}
	if m.Args != nil && m.Args.Help != "" {
		long += "\n\nArguments:\n  " + m.Args.Help
	}
	long += "\n\nPlugin: " + p.Path

	cmd := &cobra.Command{
		Use:     use,
		Short:   m.Description,
		Long:    long,
		Example: m.Example,
		Args:    pluginArgs(m.Args),
	}
	flags := cmd.Flags()
	var used []plugin.Flag
	for _, f := range m.Flags {
		if f.Name == "" || slices.Contains(reservedFlags, f.Name) || flags.Lookup(f.Name) != nil {
			a.logf("plugin %s: ignoring flag --%s (name reserved or duplicate)", p.Name, f.Name)
			continue
		}
		short := f.Short
		if len(short) != 1 || slices.Contains(reservedShort, short) || flags.ShorthandLookup(short) != nil {
			short = ""
		}
		help := f.Help
		if f.Type == plugin.TypeEnum && len(f.Values) > 0 {
			var vs []string
			for _, v := range f.Values {
				vs = append(vs, v.Value)
			}
			help += " (" + strings.Join(vs, ", ") + ")"
		}
		if f.Required {
			help += " (required)"
		}
		if f.Repeated {
			help += " (repeatable)"
		}
		def := ""
		if f.Default != nil {
			def = fmt.Sprint(f.Default)
		}
		switch {
		case f.Repeated:
			flags.StringArrayP(f.Name, short, nil, help)
		case f.Type == plugin.TypeBool:
			b, _ := f.Default.(bool)
			flags.BoolP(f.Name, short, b, help)
		default:
			flags.VarP(&typedValue{s: def, typ: f.Type}, f.Name, short, help)
		}
		used = append(used, f)
		_ = cmd.RegisterFlagCompletionFunc(f.Name, a.flagCompletion(p, f.Name, f.Values, f.Complete, f.Extensions))
	}
	cmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if m.Args != nil && (m.Args.Max < 0 || len(args) < m.Args.Max) {
			out, dir := a.flagCompletion(p, "", m.Args.Values, m.Args.Complete, m.Args.Extensions)(cmd, args, toComplete)
			// free text (or no hint): fall through to flag suggestions
			if len(out) > 0 || dir != cobra.ShellCompDirectiveNoFileComp {
				return out, dir
			}
		}
		if toComplete != "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return suggestFlags(cmd, used), cobra.ShellCompDirectiveNoFileComp
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		params, err := collectParams(cmd.Flags(), used)
		if err != nil {
			return err
		}
		return a.runPrint(cmd.Context(), p, o, params, args)
	}
	return cmd
}

// typedValue is a string flag that shows the plugin's type in help.
type typedValue struct{ s, typ string }

func (v *typedValue) String() string     { return v.s }
func (v *typedValue) Set(s string) error { v.s = s; return nil }
func (v *typedValue) Type() string {
	if v.typ == plugin.TypeEnum || v.typ == "" {
		return "string"
	}
	return v.typ
}

// suggestFlags lists flags not given yet, for TAB on an empty word. Cobra
// only offers flags after a "-" is typed, which leaves "niimbl print qr
// <TAB>" empty although the plugin has flags to offer. Required plugin
// flags come first, then the plugin's other flags, then niimbl's print flags.
func suggestFlags(cmd *cobra.Command, pluginFlags []plugin.Flag) []cobra.Completion {
	var out []cobra.Completion
	add := func(f *pflag.Flag) {
		if f == nil || f.Hidden || f.Name == "help" || (f.Changed && f.Value.Type() != "stringArray") {
			return
		}
		out = append(out, cobra.CompletionWithDesc("--"+f.Name, f.Usage))
	}
	for _, required := range []bool{true, false} {
		for _, pf := range pluginFlags {
			if pf.Required == required {
				add(cmd.Flags().Lookup(pf.Name))
			}
		}
	}
	if parent := cmd.Parent(); parent != nil {
		parent.PersistentFlags().VisitAll(add)
	}
	return out
}

func (a *app) logf(format string, args ...any) {
	if a.verbose {
		fmt.Fprintf(a.stderr, format+"\n", args...)
	}
}

func pluginArgs(spec *plugin.Args) cobra.PositionalArgs {
	if spec == nil {
		return cobra.NoArgs
	}
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < spec.Min {
			return fmt.Errorf("%s needs at least %d %s argument(s)", cmd.Name(), spec.Min, spec.Name)
		}
		if spec.Max >= 0 && len(args) > spec.Max {
			return fmt.Errorf("%s accepts at most %d %s argument(s)", cmd.Name(), spec.Max, spec.Name)
		}
		return nil
	}
}

// flagCompletion builds a completion function from a manifest hint.
func (a *app) flagCompletion(p plugins.Plugin, flag string, values []plugin.Value, hint string, exts []string) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		var out []cobra.Completion
		for _, v := range values {
			out = append(out, cobra.CompletionWithDesc(v.Value, v.Help))
		}
		switch hint {
		case plugin.CompleteFile:
			if len(exts) > 0 && len(out) == 0 {
				return exts, cobra.ShellCompDirectiveFilterFileExt
			}
			return out, cobra.ShellCompDirectiveDefault
		case plugin.CompleteDir:
			return nil, cobra.ShellCompDirectiveFilterDirs
		case plugin.CompleteDynamic:
			for _, v := range p.Complete(cmd.Context(), flag, toComplete) {
				out = append(out, cobra.CompletionWithDesc(v.Value, v.Help))
			}
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	}
}

// collectParams converts flag values to typed parameters. Flags not set
// carry their manifest default.
func collectParams(fs *pflag.FlagSet, flags []plugin.Flag) (map[string]any, error) {
	params := map[string]any{}
	for _, f := range flags {
		fl := fs.Lookup(f.Name)
		if !fl.Changed {
			if f.Required {
				return nil, fmt.Errorf("--%s is required", f.Name)
			}
			if f.Default != nil {
				params[f.Name] = f.Default
			}
			continue
		}
		if f.Repeated {
			raw, _ := fs.GetStringArray(f.Name)
			vals := make([]any, 0, len(raw))
			for _, r := range raw {
				v, err := convert(f, r)
				if err != nil {
					return nil, err
				}
				vals = append(vals, v)
			}
			params[f.Name] = vals
			continue
		}
		if f.Type == plugin.TypeBool {
			b, _ := fs.GetBool(f.Name)
			params[f.Name] = b
			continue
		}
		v, err := convert(f, fl.Value.String())
		if err != nil {
			return nil, err
		}
		params[f.Name] = v
	}
	return params, nil
}

func convert(f plugin.Flag, s string) (any, error) {
	switch f.Type {
	case plugin.TypeInt:
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("--%s: %q is not an integer", f.Name, s)
		}
		return float64(n), nil
	case plugin.TypeFloat:
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("--%s: %q is not a number", f.Name, s)
		}
		return n, nil
	case plugin.TypeBool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return nil, fmt.Errorf("--%s: %q is not true or false", f.Name, s)
		}
		return b, nil
	case plugin.TypeEnum:
		for _, v := range f.Values {
			if v.Value == s {
				return s, nil
			}
		}
		var vs []string
		for _, v := range f.Values {
			vs = append(vs, v.Value)
		}
		return nil, fmt.Errorf("--%s: %q is not one of %s", f.Name, s, strings.Join(vs, ", "))
	}
	return s, nil
}

func (a *app) runPrint(ctx context.Context, pl plugins.Plugin, o *printOpts, params map[string]any, args []string) error {
	if o.copies < 1 {
		return errors.New("--copies must be at least 1")
	}
	offline := o.label != "" && (o.dryRun || o.output != "")

	var (
		prn  *printer.Printer
		info printer.Info
		st   printer.Status
		pc   config.Printer
	)
	if offline {
		info = offlineInfo()
		if _, c, err := a.target(o.printer); err == nil {
			pc = c
		}
	} else {
		var err error
		prn, pc, err = a.connect(ctx, o.printer)
		if err != nil {
			return err
		}
		defer prn.Close()
		info = prn.Info
		if st, err = prn.Status(ctx); err != nil {
			return err
		}
		if err := checkReady(st); err != nil {
			return err
		}
		if o.label == "" {
			a.autoLookup(ctx, st)
		}
	}

	label, err := a.resolveLabel(o.label, info, st, pc)
	if err != nil {
		return err
	}
	if label.Remaining > 0 && label.Remaining < o.copies && !offline {
		fmt.Fprintf(a.stderr, "warning: only %d labels left on the roll\n", label.Remaining)
	}

	req := &plugin.RenderRequest{
		Protocol: plugin.ProtocolVersion,
		Printer: plugin.Printer{
			Model: info.Model, DPI: info.DPI, PrintheadPx: info.PrintheadPx,
			Battery: st.Battery, Serial: info.Serial, Firmware: info.Firmware,
		},
		Label:  label,
		Params: params,
		Args:   args,
	}
	if req.Args == nil {
		req.Args = []string{}
	}
	resp, err := pl.Render(ctx, req, a.stderr)
	if resp != nil {
		for _, w := range resp.Warnings {
			fmt.Fprintf(a.stderr, "%s: warning: %s\n", pl.Name, w)
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %w", pl.Name, err)
	}
	raw, err := base64.StdEncoding.DecodeString(resp.Image)
	if err != nil {
		return fmt.Errorf("%s: image is not valid base64: %w", pl.Name, err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("%s: image is not a valid PNG: %w", pl.Name, err)
	}
	if b := img.Bounds(); b.Dx() != label.WidthPx || b.Dy() != label.HeightPx {
		return fmt.Errorf("%s: image is %dx%d px, label needs %dx%d px", pl.Name, b.Dx(), b.Dy(), label.WidthPx, label.HeightPx)
	}

	if o.output != "" {
		if err := os.WriteFile(o.output, raw, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(a.stderr, "Wrote %s (%dx%d px, %s mm)\n", o.output, label.WidthPx, label.HeightPx, fmtMM(label.WidthMM, label.HeightMM))
		return nil
	}

	interactive := term.IsTerminal(int(os.Stdin.Fd()))
	if !o.noPreview {
		mode := o.preview
		if mode == "" {
			mode = os.Getenv("NIIMBL_PREVIEW")
		}
		if mode == "" {
			mode = a.cfg.Preview
		}
		if err := preview.Show(os.Stdout, img, preview.Detect(os.Stdout, mode)); err != nil {
			return err
		}
	}
	fmt.Fprintf(a.stderr, "%s mm label on %s, %d %s\n", fmtMM(label.WidthMM, label.HeightMM), info.Model, o.copies, plural(o.copies, "copy", "copies"))
	if o.dryRun {
		return nil
	}
	if !o.yes {
		if !interactive {
			return errors.New("not a terminal; pass --yes to print without confirmation")
		}
		ok, err := confirm(a, "Print?")
		if err != nil || !ok {
			return err
		}
	}

	density := o.density
	if density == 0 {
		density = pc.Density
	}
	bm := proto.EncodeImage(img, info.Direction)
	err = prn.Print(ctx, bm, printer.PrintOptions{
		Density: density,
		Copies:  o.copies,
		Progress: func(stage string, done, total int) {
			if !interactive {
				return
			}
			switch stage {
			case "send":
				fmt.Fprintf(a.stderr, "\rSending  %3d%%", done*100/total)
			case "print":
				fmt.Fprintf(a.stderr, "\rPrinted  %d/%d   ", done, total)
			}
		},
	})
	if interactive {
		fmt.Fprintln(a.stderr)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stderr, "Done.")
	return nil
}

func checkReady(st printer.Status) error {
	if st.LidClosed != nil && !*st.LidClosed {
		return errors.New("printer lid is open")
	}
	if st.PaperInserted != nil && !*st.PaperInserted {
		return errors.New("no label roll inserted")
	}
	return nil
}

func confirm(a *app, q string) (bool, error) {
	fmt.Fprintf(a.stderr, "%s [y/N] ", q)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return false, nil
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes", "j", "ja":
		return true, nil
	}
	return false, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
