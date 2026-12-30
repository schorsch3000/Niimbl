package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/ble"
	"github.com/schorsch3000/Niimbl/internal/config"
	"github.com/schorsch3000/Niimbl/internal/printer"
	"github.com/schorsch3000/Niimbl/internal/proto"
)

// FakeAddress selects the built-in simulated D110; FakeV4Address a
// simulated D110_M with protocol v4 firmware.
const (
	FakeAddress   = "fake"
	FakeV4Address = "fake-d110m"
)

// target resolves --printer to a config entry. name may be a saved printer
// name, a MAC address, an advertised name, or "fake".
func (a *app) target(name string) (string, config.Printer, error) {
	if name == "" {
		name = a.cfg.DefaultPrinter
	}
	if name == "" {
		switch len(a.cfg.Printers) {
		case 0:
			return "", config.Printer{}, errors.New(`no printer configured; run "niimbl scan" and "niimbl printer add NAME ADDRESS", or pass --printer ADDRESS`)
		case 1:
			for n := range a.cfg.Printers {
				name = n
			}
		default:
			return "", config.Printer{}, errors.New(`several printers configured but no default; run "niimbl printer default NAME" or pass --printer`)
		}
	}
	if p, ok := a.cfg.Printers[name]; ok {
		return name, p, nil
	}
	return name, config.Printer{Address: name}, nil
}

// connect opens the printer selected by --printer.
func (a *app) connect(ctx context.Context, name string) (*printer.Printer, config.Printer, error) {
	_, pc, err := a.target(name)
	if err != nil {
		return nil, pc, err
	}
	var t printer.Transport
	switch {
	case strings.EqualFold(pc.Address, FakeAddress):
		t = printer.NewFake()
	case strings.EqualFold(pc.Address, FakeV4Address):
		f := printer.NewFake()
		f.D110MV4 = true
		t = f
	default:
		cctx, cancel := context.WithTimeout(ctx, a.timeout)
		defer cancel()
		a.log.Debug("connecting", "address", pc.Address)
		conn, err := ble.Connect(cctx, pc.Address)
		if err != nil {
			return nil, pc, err
		}
		t = conn
	}
	c := printer.NewClient(t, a.log)
	if a.trace {
		c.Trace = func(dir string, p proto.Packet) {
			fmt.Fprintf(a.stderr, "%s %s\n", dir, p)
		}
	}
	p, err := printer.Open(ctx, c)
	if err != nil {
		_ = c.Close()
		return nil, pc, err
	}
	return p, pc, nil
}

func (a *app) completePrinters(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if err := a.init(); err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var out []string
	for _, n := range a.cfg.PrinterNames() {
		p := a.cfg.Printers[n]
		desc := p.Address
		if n == a.cfg.DefaultPrinter {
			desc += " (default)"
		}
		out = append(out, n+"\t"+desc)
	}
	out = append(out, FakeAddress+"\tsimulated D110, for testing plugins", FakeV4Address+"\tsimulated D110_M (protocol v4)")
	return out, cobra.ShellCompDirectiveNoFileComp
}
