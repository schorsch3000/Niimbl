package printer

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

// PrintOptions control a print job.
type PrintOptions struct {
	Density   int // 0 means model default
	LabelType int // 0 means proto.LabelWithGaps
	Copies    int // 0 means 1
	// Progress, when set, is called with sent/total packet counts and then
	// with printed/total pages.
	Progress func(stage string, done, total int)
}

// Print task variants. Different models need different command sequences;
// see niimbluelib print_tasks.
const (
	taskD110 = "d110"
	taskB1   = "b1"
	taskV4   = "v4" // niimbluelib's D110M_V4 task
)

var (
	v4TaskModels = []string{"D11_H", "B21_PRO", "B1_PRO", "C1", "EP1C"}
	b1TaskModels = []string{"D110_M", "B1", "B21_C2B", "M2_H", "N1", "D101"}
)

func (p *Printer) task() string {
	switch {
	case p.Info.Model == "D110_M" && p.Info.ProtocolVersion == 4, slices.Contains(v4TaskModels, p.Info.Model):
		return taskV4
	case slices.Contains(b1TaskModels, p.Info.Model):
		return taskB1
	case p.Info.ProtocolVersion >= 4:
		return taskV4
	}
	return taskD110
}

// Print prints bm. Its Cols must not exceed the printhead width.
func (p *Printer) Print(ctx context.Context, bm proto.Bitmap, o PrintOptions) error {
	if bm.Cols > p.Info.PrintheadPx+7 {
		return fmt.Errorf("image is %d px across the printhead, printer has %d px", bm.Cols, p.Info.PrintheadPx)
	}
	task := p.task()
	if o.Density == 0 {
		o.Density = p.Info.DensityDefault
	}
	if o.Density < p.Info.DensityMin || o.Density > p.Info.DensityMax {
		return fmt.Errorf("density %d out of range %d..%d for %s", o.Density, p.Info.DensityMin, p.Info.DensityMax, p.Info.Model)
	}
	if o.LabelType == 0 {
		o.LabelType = proto.LabelWithGaps
	}
	if o.Copies <= 0 {
		o.Copies = 1
	}
	progress := o.Progress
	if progress == nil {
		progress = func(string, int, int) {}
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	send := func(pk proto.Packet, timeout time.Duration) error {
		_, err := p.request(ctx, pk, timeout)
		return err
	}

	var setup, page []proto.Packet
	switch task {
	case taskD110:
		setup = []proto.Packet{proto.SetDensity(o.Density), proto.SetLabelType(o.LabelType), proto.PrintStart()}
		page = []proto.Packet{proto.PrintClear(), proto.PageStart(), proto.SetPageSize(bm.Rows, bm.Cols), proto.PrintQuantity(o.Copies)}
	case taskB1:
		setup = []proto.Packet{proto.SetDensity(o.Density), proto.SetLabelType(o.LabelType), proto.PrintStart7b(o.Copies)}
		page = []proto.Packet{proto.PageStart(), proto.SetPageSize6b(bm.Rows, bm.Cols, o.Copies)}
	case taskV4:
		setup = []proto.Packet{proto.SetLabelType(o.LabelType), proto.SetDensity(o.Density), proto.PrintStart9b(o.Copies, 0, 1)}
		page = []proto.Packet{proto.SetPageSize13b(bm.Rows, bm.Cols, o.Copies)}
	}
	page = append(page, bm.Packets(p.Info.PrintheadPx)...)
	page = append(page, proto.PageEnd())

	for _, pk := range setup {
		if err := send(pk, DefaultTimeout); err != nil {
			return fmt.Errorf("print setup: %w", err)
		}
	}
	// From here on, always try to end the print job so the printer does not
	// stay in print mode.
	defer func() {
		_ = send(proto.PrintEnd(), DefaultTimeout)
		if task == taskV4 {
			// some v4 printers drop the first packet after PrintEnd;
			// the official app sends a heartbeat without waiting
			_ = p.write(proto.HeartbeatReq(proto.HeartbeatAdvanced1))
		}
	}()
	if task == taskV4 {
		// some v4 printers ignore the first packet after PrintStart over
		// BLE; the official app sends a status request without waiting
		if err := p.write(proto.PrintStatusReq()); err != nil {
			return err
		}
	}

	for i, pk := range page {
		if err := send(pk, 10*time.Second); err != nil {
			return fmt.Errorf("sending page: %w", err)
		}
		progress("send", i+1, len(page))
	}

	// poll until the printer reports all copies done
	deadline := time.Now().Add(5 * time.Second)
	last := -1
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		r, err := p.request(ctx, proto.PrintStatusReq(), DefaultTimeout)
		if err != nil {
			if time.Now().After(deadline) {
				return fmt.Errorf("waiting for print: %w", err)
			}
		} else {
			st, err := proto.ParsePrintStatus(r)
			if err != nil {
				return err
			}
			if st.Error != 0 {
				return proto.PrintError{Code: st.Error}
			}
			if st.Page != last {
				last = st.Page
				deadline = time.Now().Add(5 * time.Second)
				progress("print", st.Page, o.Copies)
			}
			if st.Page >= o.Copies {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("print stalled at page %d of %d", st.Page, o.Copies)
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
}
