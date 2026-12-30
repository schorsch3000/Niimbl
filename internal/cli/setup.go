package cli

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/ble"
	"github.com/schorsch3000/Niimbl/internal/config"
)

func (a *app) scanCmd() *cobra.Command {
	var dur time.Duration
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Find printers nearby",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), dur)
			defer cancel()
			fmt.Fprintf(a.stderr, "Scanning for %s...\n", dur)
			n := 0
			var mu sync.Mutex
			err := ble.Scan(ctx, func(d ble.Device) {
				mu.Lock()
				defer mu.Unlock()
				n++
				fmt.Fprintf(a.stdout, "%s\t%s\t%d dBm\n", d.Address, d.Name, d.RSSI)
			})
			if err != nil {
				return err
			}
			if n == 0 {
				return errors.New("no printers found; is the printer on and not connected to another device?")
			}
			fmt.Fprintln(a.stderr, `Save one with: niimbl printer add NAME ADDRESS`)
			return nil
		},
	}
	cmd.Flags().DurationVarP(&dur, "duration", "d", 5*time.Second, "how long to scan")
	return cmd
}

func (a *app) printerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "printer",
		Aliases: []string{"printers"},
		Short:   "Manage saved printers",
	}

	var makeDefault bool
	var density int
	var label string
	add := &cobra.Command{
		Use:   "add NAME [ADDRESS]",
		Short: "Save a printer under a name",
		Long: `Save a printer under a name. ADDRESS is the Bluetooth MAC address or the
advertised name (see "niimbl scan"). Without ADDRESS, niimbl scans and
saves the printer if exactly one is found.

The first saved printer becomes the default.`,
		Example: "  niimbl printer add desk 01:23:45:67:89:AB\n  niimbl printer add desk",
		Args:    cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			addr := ""
			if len(args) == 2 {
				addr = args[1]
			} else {
				ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
				defer cancel()
				fmt.Fprintln(a.stderr, "Scanning...")
				var found []ble.Device
				var mu sync.Mutex
				if err := ble.Scan(ctx, func(d ble.Device) { mu.Lock(); found = append(found, d); mu.Unlock() }); err != nil {
					return err
				}
				switch len(found) {
				case 0:
					return errors.New("no printer found")
				case 1:
					addr = found[0].Address
					fmt.Fprintf(a.stderr, "Found %s (%s)\n", found[0].Name, addr)
				default:
					var s []string
					for _, d := range found {
						s = append(s, d.Address+" "+d.Name)
					}
					return fmt.Errorf("several printers found, pass ADDRESS:\n  %s", strings.Join(s, "\n  "))
				}
			}
			if label != "" {
				if _, err := config.ParseSize(label); err != nil {
					return err
				}
			}
			a.cfg.Printers[name] = config.Printer{Address: addr, Density: density, Label: label}
			if makeDefault || a.cfg.DefaultPrinter == "" {
				a.cfg.DefaultPrinter = name
			}
			return a.saveConfig()
		},
	}
	add.Flags().BoolVar(&makeDefault, "default", false, "make this the default printer")
	add.Flags().IntVar(&density, "density", 0, "default print density for this printer")
	add.Flags().StringVar(&label, "label", "", "label size to use when the roll size is unknown, e.g. 40x12")
	_ = add.RegisterFlagCompletionFunc("label", a.completeLabelSizes)

	list := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List saved printers",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(a.cfg.Printers) == 0 {
				fmt.Fprintln(a.stderr, `No printers saved. Use "niimbl scan" and "niimbl printer add".`)
				return nil
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "NAME\tADDRESS\tDENSITY\tLABEL\t")
			for _, n := range a.cfg.PrinterNames() {
				p := a.cfg.Printers[n]
				mark := ""
				if n == a.cfg.DefaultPrinter {
					mark = " *"
				}
				d := "-"
				if p.Density > 0 {
					d = fmt.Sprint(p.Density)
				}
				l := p.Label
				if l == "" {
					l = "-"
				}
				fmt.Fprintf(tw, "%s%s\t%s\t%s\t%s\t\n", n, mark, p.Address, d, l)
			}
			return tw.Flush()
		},
	}

	remove := &cobra.Command{
		Use:               "remove NAME",
		Aliases:           []string{"rm"},
		Short:             "Forget a saved printer",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeSavedPrinters,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, ok := a.cfg.Printers[args[0]]; !ok {
				return fmt.Errorf("no printer named %q", args[0])
			}
			delete(a.cfg.Printers, args[0])
			if a.cfg.DefaultPrinter == args[0] {
				a.cfg.DefaultPrinter = ""
			}
			return a.saveConfig()
		},
	}

	def := &cobra.Command{
		Use:               "default NAME",
		Short:             "Set the default printer",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeSavedPrinters,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, ok := a.cfg.Printers[args[0]]; !ok {
				return fmt.Errorf("no printer named %q", args[0])
			}
			a.cfg.DefaultPrinter = args[0]
			return a.saveConfig()
		},
	}

	cmd.AddCommand(add, list, remove, def)
	return cmd
}

func (a *app) completeSavedPrinters(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	c, d := a.completePrinters(cmd, args, toComplete)
	// drop the fake entries, they are not saved
	return c[:len(c)-2], d
}

func (a *app) labelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "label",
		Aliases: []string{"labels"},
		Short:   "Manage known label roll sizes",
		Long: `The printer reads the label roll's RFID tag, which holds a barcode but not
the label size. niimbl remembers the size for each barcode, so you only
need to tell it once per roll type.

Sizes are given in millimetres as WIDTHxHEIGHT in either order, e.g.
40x12 for the common D110 roll.`,
	}

	var printerName string
	set := &cobra.Command{
		Use:               "set SIZE",
		Short:             "Remember the size of the inserted roll",
		Example:           "  niimbl label set 40x12",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeLabelSizes,
		RunE: func(cmd *cobra.Command, args []string) error {
			size, err := config.ParseSize(args[0])
			if err != nil {
				return err
			}
			p, _, err := a.connect(cmd.Context(), printerName)
			if err != nil {
				return err
			}
			defer p.Close()
			st, err := p.Status(cmd.Context())
			if err != nil {
				return err
			}
			if st.Rfid == nil || !st.Rfid.Present || st.Rfid.Barcode == "" {
				return errors.New(`the inserted roll has no readable RFID tag; set a fixed size with "niimbl printer add NAME ADDRESS --label SIZE" or pass --label when printing`)
			}
			a.cfg.Labels[st.Rfid.Barcode] = size.String()
			if err := a.saveConfig(); err != nil {
				return err
			}
			fmt.Fprintf(a.stderr, "Roll %s is now known as %s mm\n", st.Rfid.Barcode, size)
			return nil
		},
	}
	set.Flags().StringVarP(&printerName, "printer", "p", "", "printer name or address")
	_ = set.RegisterFlagCompletionFunc("printer", a.completePrinters)

	list := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List known roll barcodes and sizes",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			codes := make([]string, 0, len(a.cfg.Labels))
			for c := range a.cfg.Labels {
				codes = append(codes, c)
			}
			sort.Strings(codes)
			tw := tabwriter.NewWriter(a.stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "BARCODE\tSIZE\t")
			for _, c := range codes {
				fmt.Fprintf(tw, "%s\t%s\t\n", c, a.cfg.Labels[c])
			}
			return tw.Flush()
		},
	}

	forget := &cobra.Command{
		Use:     "forget BARCODE",
		Aliases: []string{"rm"},
		Short:   "Forget a roll barcode",
		Args:    cobra.ExactArgs(1),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if err := a.init(); err != nil || len(args) > 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			var out []string
			for c, s := range a.cfg.Labels {
				out = append(out, c+"\t"+s)
			}
			return out, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, ok := a.cfg.Labels[args[0]]; !ok {
				return fmt.Errorf("unknown barcode %q", args[0])
			}
			delete(a.cfg.Labels, args[0])
			return a.saveConfig()
		},
	}

	cmd.AddCommand(set, a.labelLookupCmd(), list, forget)
	return cmd
}

func (a *app) completeLabelSizes(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if err := a.init(); err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	seen := map[string]bool{}
	var out []string
	for _, s := range a.cfg.Labels {
		if !seen[s] {
			seen[s] = true
			out = append(out, s+"\tknown roll")
		}
	}
	for _, s := range config.CommonSizes {
		if !seen[s] {
			seen[s] = true
			out = append(out, s+"\tmm")
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}
