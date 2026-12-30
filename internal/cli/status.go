package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/config"
	"github.com/schorsch3000/Niimbl/internal/printer"
	"github.com/schorsch3000/Niimbl/internal/proto"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

func (a *app) statusCmd() *cobra.Command {
	var printerName string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show printer, battery and label roll state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			p, pc, err := a.connect(cmd.Context(), printerName)
			if err != nil {
				return err
			}
			defer p.Close()
			st, err := p.Status(cmd.Context())
			if err != nil {
				return err
			}
			a.autoLookup(cmd.Context(), st)
			lbl, lerr := a.resolveLabel("", p.Info, st, pc)
			if asJSON {
				out := struct {
					Printer printer.Info   `json:"printer"`
					Status  printer.Status `json:"status"`
					Label   *plugin.Label  `json:"label,omitempty"`
				}{p.Info, st, nil}
				if lerr == nil {
					out.Label = &lbl
				}
				enc := json.NewEncoder(a.stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(out)
			}

			tw := tabwriter.NewWriter(a.stdout, 0, 4, 2, ' ', 0)
			row := func(k, v string) { fmt.Fprintf(tw, "%s\t%s\n", k, v) }
			row("Printer", fmt.Sprintf("%s (model id %d, %d dpi, %d px head)", p.Info.Model, p.Info.ModelID, p.Info.DPI, p.Info.PrintheadPx))
			if p.Info.Firmware != "" {
				fw := p.Info.Firmware
				if p.Info.Hardware != "" {
					fw += ", hardware " + p.Info.Hardware
				}
				if p.Info.ProtocolVersion > 0 {
					fw += fmt.Sprintf(", protocol v%d", p.Info.ProtocolVersion)
				}
				row("Firmware", fw)
			}
			if p.Info.Serial != "" {
				row("Serial", p.Info.Serial)
			}
			if p.Info.MAC != "" {
				row("Address", p.Info.MAC)
			}
			if st.Battery != nil {
				row("Battery", fmt.Sprintf("%d%%", *st.Battery))
			}
			if st.LidClosed != nil {
				row("Lid", map[bool]string{true: "closed", false: "OPEN"}[*st.LidClosed])
			}
			if st.PaperInserted != nil {
				row("Paper", map[bool]string{true: "inserted", false: "none"}[*st.PaperInserted])
			}
			if r := st.Rfid; r != nil && r.Present {
				row("Roll", fmt.Sprintf("%s, barcode %s, serial %s", proto.LabelTypeName(r.Type), r.Barcode, r.Serial))
				row("Labels", fmt.Sprintf("%d left (%d of %d used)", max(0, r.Total-r.Used), r.Used, r.Total))
			} else if r != nil {
				row("Roll", "no RFID tag found")
			}
			if lerr == nil {
				row("Label size", fmt.Sprintf("%s mm, %dx%d px canvas (from %s)", fmtMM(lbl.WidthMM, lbl.HeightMM), lbl.WidthPx, lbl.HeightPx, lbl.Source))
			} else {
				row("Label size", lerr.Error())
			}
			return tw.Flush()
		},
	}
	cmd.Flags().StringVarP(&printerName, "printer", "p", "", "printer name or address")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	_ = cmd.RegisterFlagCompletionFunc("printer", a.completePrinters)
	return cmd
}

func fmtMM(w, h float64) string {
	return config.Size{A: w, B: h}.String()
}

// resolveLabel decides the label size, in priority order: the --label
// flag, the geometry reported by the printer, the learned size for the
// roll's barcode, and the printer's configured fallback.
func (a *app) resolveLabel(flag string, info printer.Info, st printer.Status, pc config.Printer) (plugin.Label, error) {
	var (
		size   config.Size
		source string
		err    error
	)
	barcode := ""
	if st.Rfid != nil && st.Rfid.Present {
		barcode = st.Rfid.Barcode
	}
	switch {
	case flag != "":
		size, err = config.ParseSize(flag)
		source = "flag"
	case st.Paper != nil && st.Paper.Valid && st.Paper.WidthMM > 0 && st.Paper.HeightMM > 0:
		size, source = config.Size{A: st.Paper.WidthMM, B: st.Paper.HeightMM}, "printer"
	case barcode != "" && a.cfg.Labels[barcode] != "":
		size, err = config.ParseSize(a.cfg.Labels[barcode])
		source = "roll"
	case pc.Label != "":
		size, err = config.ParseSize(pc.Label)
		source = "config"
	default:
		if barcode == "" {
			return plugin.Label{}, errors.New(`label size unknown: pass --label, or set a fallback with "niimbl printer add NAME ADDRESS --label SIZE"`)
		}
		return plugin.Label{}, fmt.Errorf(`label size unknown for roll %s: run "niimbl label lookup" or "niimbl label set WIDTHxHEIGHT" once, or pass --label`, barcode)
	}
	if err != nil {
		return plugin.Label{}, err
	}
	l := canvas(size, info)
	l.Source = source
	if r := st.Rfid; r != nil && r.Present {
		l.Type = proto.LabelTypeName(r.Type)
		l.Barcode, l.Total, l.Used, l.Remaining = r.Barcode, r.Total, r.Used, max(0, r.Total-r.Used)
	}
	return l, nil
}

// canvas computes the plugin canvas in reading orientation. For printers
// that print sideways ("left", like the D110) the shorter side runs across
// the printhead and the canvas is landscape. For "top" printers the first
// number is the width across the printhead.
func canvas(s config.Size, info printer.Info) plugin.Label {
	across, along := s.A, s.B
	if info.Direction == "left" {
		across, along = math.Min(s.A, s.B), math.Max(s.A, s.B)
	}
	pxPerMM := float64(info.DPI) / 25.4
	acrossPx := min(int(math.Round(across*pxPerMM)), info.PrintheadPx)
	alongPx := int(math.Round(along * pxPerMM))
	l := plugin.Label{DPI: info.DPI}
	if info.Direction == "left" {
		l.WidthMM, l.HeightMM, l.WidthPx, l.HeightPx = along, across, alongPx, acrossPx
	} else {
		l.WidthMM, l.HeightMM, l.WidthPx, l.HeightPx = across, along, acrossPx, alongPx
	}
	return l
}

// offlineInfo is used when rendering without a printer (--dry-run or
// --output together with --label): a D110.
func offlineInfo() printer.Info {
	m, _ := proto.ModelByID(2304)
	return printer.Info{Model: m.Name + " (offline)", ModelID: 2304, DPI: m.DPI, Direction: m.Direction, PrintheadPx: 96,
		DensityMin: m.DensityMin, DensityMax: m.DensityMax, DensityDefault: m.DensityDefault}
}
