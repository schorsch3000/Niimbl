package printer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

// Info is static printer information, gathered once after connecting.
type Info struct {
	Model           string `json:"model"`
	ModelID         int    `json:"model_id"`
	DPI             int    `json:"dpi"`
	Direction       string `json:"direction"`
	PrintheadPx     int    `json:"printhead_px"`
	DensityMin      int    `json:"density_min"`
	DensityMax      int    `json:"density_max"`
	DensityDefault  int    `json:"density_default"`
	Serial          string `json:"serial,omitempty"`
	MAC             string `json:"mac,omitempty"`
	Firmware        string `json:"firmware,omitempty"`
	Hardware        string `json:"hardware,omitempty"`
	ProtocolVersion int    `json:"protocol_version"`
}

// Status is the live printer state.
type Status struct {
	Battery       *int             `json:"battery,omitempty"`
	LidClosed     *bool            `json:"lid_closed,omitempty"`
	PaperInserted *bool            `json:"paper_inserted,omitempty"`
	Rfid          *proto.Rfid      `json:"rfid,omitempty"`
	Paper         *proto.PaperInfo `json:"paper,omitempty"`
}

// Printer is a connected, negotiated printer.
type Printer struct {
	*Client
	Info Info
}

// Open negotiates the connection and reads static info.
func Open(ctx context.Context, c *Client) (*Printer, error) {
	p := &Printer{Client: c}

	r, err := c.Request(ctx, proto.Connect(), DefaultTimeout)
	if err != nil {
		return nil, fmt.Errorf("connect handshake: %w", err)
	}
	res, err := proto.ParseConnect(r)
	if err != nil {
		return nil, err
	}
	switch res {
	case proto.ConnectConnectedNew:
		p.Info.ProtocolVersion = 1
	case proto.ConnectConnectedV3:
		if r, err := c.Request(ctx, proto.StatusDataReq(), DefaultTimeout); err == nil {
			p.Info.ProtocolVersion = proto.ParseStatusData(r).ProtocolVersion
		}
	case proto.ConnectDisconnect, proto.ConnectFirmwareErrors:
		return nil, fmt.Errorf("printer refused connection (code %d)", res)
	}

	r, err = c.Request(ctx, proto.Info(proto.InfoModelID), DefaultTimeout)
	if err != nil {
		return nil, fmt.Errorf("read model id: %w", err)
	}
	if p.Info.ModelID, err = proto.ParseModelID(r); err != nil {
		return nil, err
	}
	m, ok := proto.ModelByID(p.Info.ModelID)
	if !ok {
		// unknown model: assume D110-like defaults, it is the most common
		c.log.Warn("unknown printer model, assuming D110 defaults", "model_id", p.Info.ModelID)
		m = proto.Model{Name: fmt.Sprintf("unknown-%d", p.Info.ModelID), DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2}
	}
	p.Info.Model = m.Name
	p.Info.DPI = m.DPI
	p.Info.Direction = m.Direction
	p.Info.DensityMin, p.Info.DensityMax, p.Info.DensityDefault = m.DensityMin, m.DensityMax, m.DensityDefault

	if r, err := c.Request(ctx, proto.Info(proto.InfoSerialNumber), DefaultTimeout); err == nil {
		p.Info.Serial = proto.ParseSerial(r)
	}
	if r, err := c.Request(ctx, proto.Info(proto.InfoBluetoothAddress), DefaultTimeout); err == nil {
		p.Info.MAC = proto.ParseMAC(r)
	}
	if r, err := c.Request(ctx, proto.HeartbeatReq(proto.HeartbeatPrinterInfo), DefaultTimeout); err == nil {
		if hi, err := proto.ParseHeadInfo(r); err == nil {
			p.Info.PrintheadPx = hi.PrintheadWidth
			p.Info.Firmware = hi.SoftwareVersion
			p.Info.Hardware = hi.HardwareVersion
		}
	}
	if p.Info.Firmware == "" {
		if r, err := c.Request(ctx, proto.Info(proto.InfoSoftwareVersion), DefaultTimeout); err == nil {
			p.Info.Firmware, _ = proto.ParseVersion(r)
		}
		if r, err := c.Request(ctx, proto.Info(proto.InfoHardwareVersion), DefaultTimeout); err == nil {
			p.Info.Hardware, _ = proto.ParseVersion(r)
		}
	}
	if p.Info.PrintheadPx == 0 {
		// D110 and friends: 12 mm head at 203 dpi
		p.Info.PrintheadPx = 96
		c.log.Debug("printhead width unknown, assuming 96 px")
	}
	return p, nil
}

// Status reads battery, lid, and label roll information.
func (p *Printer) Status(ctx context.Context) (Status, error) {
	var s Status
	kind := proto.HeartbeatAdvanced1
	if p.Info.ProtocolVersion >= 3 {
		kind = proto.HeartbeatAdvanced2
	}
	if r, err := p.Request(ctx, proto.HeartbeatReq(kind), DefaultTimeout); err == nil {
		if hb, err := proto.ParseHeartbeat(r, p.Info.ModelID); err == nil {
			s.Battery, s.LidClosed, s.PaperInserted = hb.Battery, hb.LidClosed, hb.PaperInserted
		} else {
			p.log.Debug("heartbeat parse failed", "err", err)
		}
	} else {
		p.log.Debug("heartbeat failed", "err", err)
	}
	if s.Battery == nil {
		if r, err := p.Request(ctx, proto.Info(proto.InfoBattery), DefaultTimeout); err == nil {
			if v, err := proto.ParseBattery(r); err == nil {
				s.Battery = &v
			}
		}
	}
	// RFID reads can be slow on some models.
	r, err := p.Request(ctx, proto.RfidReq(), 5500*time.Millisecond)
	if err != nil {
		if ctx.Err() != nil {
			return s, ctx.Err()
		}
		p.log.Debug("rfid read failed", "err", err)
	} else if rf, err := proto.ParseRfid(r); err == nil {
		s.Rfid = &rf
	}
	if r, err := p.Request(ctx, proto.PaperInfoReq(), DefaultTimeout); err == nil {
		if pi := proto.ParsePaperInfo(r); pi.Valid {
			s.Paper = &pi
		}
	} else if !errors.Is(err, ErrNotSupported) {
		p.log.Debug("paper info failed", "err", err)
	}
	return s, nil
}
