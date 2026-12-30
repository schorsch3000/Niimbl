package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/config"
	"github.com/schorsch3000/Niimbl/internal/lookup"
	"github.com/schorsch3000/Niimbl/internal/printer"
)

// LookupNiimbot is the label_lookup value for NIIMBOT's database.
const LookupNiimbot = "niimbot"

// lookupAndSave looks up barcode online and remembers the size.
func (a *app) lookupAndSave(ctx context.Context, barcode string) (lookup.Label, error) {
	l, err := lookup.Niimbot(ctx, barcode)
	if err != nil {
		return l, err
	}
	a.cfg.Labels[barcode] = config.Size{A: l.Width, B: l.Height}.String()
	return l, a.saveConfig()
}

// autoLookup resolves an unknown roll when label_lookup is enabled.
// Failures are reported but never stop the command.
func (a *app) autoLookup(ctx context.Context, st printer.Status) {
	if a.cfg.LabelLookup == "" || st.Rfid == nil || !st.Rfid.Present || st.Rfid.Barcode == "" {
		return
	}
	if st.Paper != nil && st.Paper.Valid || a.cfg.Labels[st.Rfid.Barcode] != "" {
		return
	}
	if a.cfg.LabelLookup != LookupNiimbot {
		fmt.Fprintf(a.stderr, "warning: unknown label_lookup %q in config (want %q)\n", a.cfg.LabelLookup, LookupNiimbot)
		return
	}
	l, err := a.lookupAndSave(ctx, st.Rfid.Barcode)
	if err != nil {
		fmt.Fprintf(a.stderr, "warning: %v\n", err)
		return
	}
	fmt.Fprintf(a.stderr, "Looked up roll %s: %s, %s mm (saved)\n", l.Barcode, l.Name, a.cfg.Labels[l.Barcode])
}

func (a *app) labelLookupCmd() *cobra.Command {
	var printerName string
	cmd := &cobra.Command{
		Use:   "lookup [BARCODE]",
		Short: "Look up a roll's size in NIIMBOT's online database and remember it",
		Long: `Look up a roll's size in NIIMBOT's online label database and remember it.
Without BARCODE, the inserted roll's barcode is read from the printer.

This sends the barcode to print.niimbot.com. The endpoint is undocumented
and may change. Set label_lookup = "niimbot" in the config to do this
automatically for unknown rolls.`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			var barcode string
			if len(args) == 1 {
				barcode = args[0]
			} else {
				p, _, err := a.connect(cmd.Context(), printerName)
				if err != nil {
					return err
				}
				st, err := p.Status(cmd.Context())
				p.Close()
				if err != nil {
					return err
				}
				if st.Rfid == nil || !st.Rfid.Present || st.Rfid.Barcode == "" {
					return errors.New("the inserted roll has no readable RFID tag")
				}
				barcode = st.Rfid.Barcode
			}
			l, err := a.lookupAndSave(cmd.Context(), barcode)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "%s\t%s\t%s mm\n", l.Barcode, l.Name, a.cfg.Labels[barcode])
			return nil
		},
	}
	cmd.Flags().StringVarP(&printerName, "printer", "p", "", "printer name or address")
	_ = cmd.RegisterFlagCompletionFunc("printer", a.completePrinters)
	return cmd
}
