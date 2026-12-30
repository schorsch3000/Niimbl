package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/printer"
	"github.com/schorsch3000/Niimbl/internal/proto"
)

// setting is a printer setting stored in the printer itself.
type setting struct {
	help   string
	values []cobra.Completion
	get    func(cmd *cobra.Command, p *printer.Printer) (string, error)
	set    func(cmd *cobra.Command, p *printer.Printer, v string) error
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func parseOnOff(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "on", "true", "yes", "1":
		return true, nil
	case "off", "false", "no", "0":
		return false, nil
	}
	return false, fmt.Errorf("want on or off, got %q", s)
}

func soundSetting(item int, help string) setting {
	return setting{
		help:   help,
		values: []cobra.Completion{"on", "off"},
		get: func(cmd *cobra.Command, p *printer.Printer) (string, error) {
			on, err := p.Sound(cmd.Context(), item)
			return onOff(on), err
		},
		set: func(cmd *cobra.Command, p *printer.Printer, v string) error {
			on, err := parseOnOff(v)
			if err != nil {
				return err
			}
			return p.SetSound(cmd.Context(), item, on)
		},
	}
}

var settings = map[string]setting{
	"auto-shutdown": {
		help: "turn off after being idle, level 1-4",
		values: func() []cobra.Completion {
			var out []cobra.Completion
			for i := 1; i <= 4; i++ {
				out = append(out, cobra.CompletionWithDesc(strconv.Itoa(i), proto.AutoShutdownLevels[i]))
			}
			return out
		}(),
		get: func(cmd *cobra.Command, p *printer.Printer) (string, error) {
			v, err := p.AutoShutdown(cmd.Context())
			if err != nil {
				return "", err
			}
			if v >= 1 && v < len(proto.AutoShutdownLevels) {
				return fmt.Sprintf("%d (%s)", v, proto.AutoShutdownLevels[v]), nil
			}
			return strconv.Itoa(v), nil
		},
		set: func(cmd *cobra.Command, p *printer.Printer, v string) error {
			n, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("want a level 1-4, got %q", v)
			}
			return p.SetAutoShutdown(cmd.Context(), n)
		},
	},
	"connection-sound": soundSetting(proto.SoundConnection, "beep when a device connects"),
	"power-sound":      soundSetting(proto.SoundPower, "beep when turning on and off"),
}

func settingNames() []string {
	names := make([]string, 0, len(settings))
	for n := range settings {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (a *app) settingsCmd() *cobra.Command {
	var printerName string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "settings",
		Short: "Show or change settings stored in the printer",
		Long: `Show or change settings stored in the printer itself.

Settings:
  auto-shutdown      turn off after being idle, level 1-4 (minutes depend on model)
  connection-sound   beep when a device connects (on/off)
  power-sound        beep when turning on and off (on/off)

Settings a model does not support are shown as "not supported".`,
		Example: "  niimbl settings\n  niimbl settings set auto-shutdown 4\n  niimbl settings set connection-sound off",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			p, _, err := a.connect(cmd.Context(), printerName)
			if err != nil {
				return err
			}
			defer p.Close()
			values := map[string]string{}
			for _, n := range settingNames() {
				v, err := settings[n].get(cmd, p)
				switch {
				case errors.Is(err, printer.ErrNotSupported):
					v = "not supported"
				case err != nil:
					if cmd.Context().Err() != nil {
						return err
					}
					v = "error: " + err.Error()
				}
				values[n] = v
			}
			if asJSON {
				enc := json.NewEncoder(a.stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(values)
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 4, 2, ' ', 0)
			for _, n := range settingNames() {
				fmt.Fprintf(tw, "%s\t%s\n", n, values[n])
			}
			return tw.Flush()
		},
	}
	cmd.PersistentFlags().StringVarP(&printerName, "printer", "p", "", "printer name or address")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	_ = cmd.RegisterFlagCompletionFunc("printer", a.completePrinters)

	set := &cobra.Command{
		Use:   "set SETTING VALUE",
		Short: "Change a printer setting",
		Args:  cobra.ExactArgs(2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
			switch len(args) {
			case 0:
				var out []cobra.Completion
				for _, n := range settingNames() {
					out = append(out, cobra.CompletionWithDesc(n, settings[n].help))
				}
				return out, cobra.ShellCompDirectiveNoFileComp
			case 1:
				if s, ok := settings[args[0]]; ok {
					return s.values, cobra.ShellCompDirectiveNoFileComp
				}
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			s, ok := settings[args[0]]
			if !ok {
				return fmt.Errorf("unknown setting %q (want one of %s)", args[0], strings.Join(settingNames(), ", "))
			}
			p, _, err := a.connect(cmd.Context(), printerName)
			if err != nil {
				return err
			}
			defer p.Close()
			if err := s.set(cmd, p, args[1]); err != nil {
				if errors.Is(err, printer.ErrNotSupported) {
					return fmt.Errorf("%s is not supported by %s", args[0], p.Info.Model)
				}
				return fmt.Errorf("%s: %w", args[0], err)
			}
			v, err := s.get(cmd, p)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "%s\t%s\n", args[0], v)
			return nil
		},
	}
	cmd.AddCommand(set)
	return cmd
}
