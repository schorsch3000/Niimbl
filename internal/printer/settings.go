package printer

import (
	"context"
	"fmt"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

// Sound reads a sound setting (proto.SoundConnection or proto.SoundPower).
func (p *Printer) Sound(ctx context.Context, item int) (bool, error) {
	r, err := p.Request(ctx, proto.GetSound(item), DefaultTimeout)
	if err != nil {
		return false, err
	}
	if len(r.Data) != 3 {
		return false, fmt.Errorf("sound setting: unexpected response % x", r.Data)
	}
	return r.Data[2] != 0, nil
}

// SetSound changes a sound setting.
func (p *Printer) SetSound(ctx context.Context, item int, on bool) error {
	_, err := p.Request(ctx, proto.SetSound(item, on), DefaultTimeout)
	return err
}

// AutoShutdown reads the auto shutdown level (1-4).
func (p *Printer) AutoShutdown(ctx context.Context) (int, error) {
	r, err := p.Request(ctx, proto.Info(proto.InfoAutoShutdownTime), DefaultTimeout)
	if err != nil {
		return 0, err
	}
	if len(r.Data) != 1 {
		return 0, fmt.Errorf("auto shutdown: unexpected response % x", r.Data)
	}
	return int(r.Data[0]), nil
}

// SetAutoShutdown sets the auto shutdown level (1-4).
func (p *Printer) SetAutoShutdown(ctx context.Context, level int) error {
	if level < 1 || level > 4 {
		return fmt.Errorf("auto shutdown level must be 1-4, got %d", level)
	}
	r, err := p.Request(ctx, proto.SetAutoShutdown(level), DefaultTimeout)
	if err != nil {
		return err
	}
	if !proto.ParseBool(r) {
		return fmt.Errorf("printer rejected auto shutdown level %d", level)
	}
	return nil
}
