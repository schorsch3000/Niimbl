package printer

import (
	"sync"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

// Fake is an in-memory transport that behaves like a D110 with a 12x40 mm
// roll inserted. It is used by tests and by the "fake" printer address,
// so plugins and the print flow can be developed without hardware.
type Fake struct {
	// D110MV4 makes it answer like a D110_M with protocol v4 firmware
	// (responses taken from a real printer's trace).
	D110MV4 bool
	// Sent records every packet received, for tests.
	Sent []proto.Packet

	mu       sync.Mutex
	sounds   map[byte]byte
	shutdown byte
	recv     func([]byte)
	dec      proto.Decoder
	copies   int
	printed  int
	Rows     int // rows received for the last page
	RowBytes map[int][]byte
}

func NewFake() *Fake {
	return &Fake{sounds: map[byte]byte{proto.SoundConnection: 1, proto.SoundPower: 1}, shutdown: 2}
}

func (f *Fake) SetReceiver(fn func([]byte)) { f.recv = fn }
func (f *Fake) Close() error                { return nil }

func (f *Fake) Write(b []byte) error {
	if len(b) > 0 && b[0] == 0x03 {
		b = b[1:] // connect prefix
	}
	f.mu.Lock()
	ps, err := f.dec.Feed(b)
	f.mu.Unlock()
	if err != nil {
		return err
	}
	for _, p := range ps {
		if r, ok := f.answer(p); ok {
			go f.recv(r.Bytes())
		}
	}
	return nil
}

func (f *Fake) answer(p proto.Packet) (proto.Packet, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Sent = append(f.Sent, p)
	ok := func(cmd byte) (proto.Packet, bool) { return proto.Packet{Cmd: cmd, Data: []byte{1}}, true }
	switch p.Cmd {
	case proto.CmdConnect:
		if f.D110MV4 {
			return proto.Packet{Cmd: proto.RspConnect, Data: []byte{3}}, true
		}
		return ok(proto.RspConnect)
	case proto.CmdPrinterStatusData:
		return proto.Packet{Cmd: proto.RspPrinterStatusData, Data: []byte{0x30, 0x30, 0x23, 0x28, 0, 0xc8, 0, 0, 0, 0x0a, 0, 3, 1, 0x12, 0xee, 0}}, true
	case proto.CmdPrinterInfo:
		key := p.Data[0]
		var d []byte
		switch key {
		case proto.InfoModelID:
			d = []byte{0x09, 0x00} // 2304 = D110
			if f.D110MV4 {
				d = []byte{0x09, 0x10} // 2320 = D110_M
			}
		case proto.InfoSerialNumber:
			d = []byte("FAKE0D110")
		case proto.InfoBluetoothAddress:
			d = []byte{0x66, 0x55, 0x44, 0x33, 0x22, 0x11}
		case proto.InfoBattery:
			d = []byte{3}
		case proto.InfoSoftwareVersion, proto.InfoHardwareVersion:
			d = []byte{5, 30}
		case proto.InfoAutoShutdownTime:
			d = []byte{f.shutdown}
		default:
			return proto.Packet{Cmd: proto.RspNotSupported}, true
		}
		return proto.Packet{Cmd: 0x40 + key, Data: d}, true
	case proto.CmdHeartbeat:
		switch p.Data[0] {
		case proto.HeartbeatAdvanced2:
			return proto.Packet{Cmd: proto.RspHeartbeatAdvanced2, Data: []byte{0x0f, 0xdb, 4, 0x45, 0, 0, 1, 0, 0, 0, 0}}, true
		case proto.HeartbeatPrinterInfo:
			return proto.Packet{Cmd: proto.RspHeartbeatPrinterInfo, Data: []byte{1, 20, 5, 30, 0, 96, 2, 1, 1, 0}}, true
		default:
			// D110 lid flag is inverted: 1 means closed
			return proto.Packet{Cmd: proto.RspHeartbeatAdvanced1, Data: []byte{0, 0, 0, 0, 0, 0, 0, 0, 1, 3}}, true
		}
	case proto.CmdRfidInfo:
		d := []byte{0xde, 0xad, 0xbe, 0xef, 0, 0, 0, 1}
		d = append(d, 8)
		d = append(d, "01222281"...) // a real 40x12 mm roll
		d = append(d, 10)
		d = append(d, "FAKEROLL01"...)
		d = append(d, 0, 160, 0, byte(42+f.printed), proto.LabelWithGaps)
		return proto.Packet{Cmd: proto.RspRfidInfo, Data: d}, true
	case proto.CmdSoundSettings:
		if p.Data[0] == 1 {
			f.sounds[p.Data[1]] = p.Data[2]
		}
		return proto.Packet{Cmd: proto.RspSoundSettings, Data: []byte{p.Data[0], p.Data[1], f.sounds[p.Data[1]]}}, true
	case proto.CmdSetAutoShutdown:
		f.shutdown = p.Data[0]
		return ok(proto.RspSetAutoShutdown)
	case proto.CmdGetPaperInfo:
		return proto.Packet{Cmd: proto.RspNotSupported}, true
	case proto.CmdSetDensity:
		return ok(proto.RspSetDensity)
	case proto.CmdSetLabelType:
		return ok(proto.RspSetLabelType)
	case proto.CmdPrintStart:
		f.copies, f.printed = 0, 0
		return ok(proto.RspPrintStart)
	case proto.CmdPrintClear:
		return ok(proto.RspPrintClear)
	case proto.CmdPageStart:
		f.Rows, f.RowBytes = 0, map[int][]byte{}
		return ok(proto.RspPageStart)
	case proto.CmdSetPageSize:
		// v4 printers get no PageStart; the page starts here
		f.RowBytes = map[int][]byte{}
		f.Rows = int(p.Data[0])<<8 | int(p.Data[1])
		if len(p.Data) >= 6 {
			f.copies = int(p.Data[4])<<8 | int(p.Data[5])
		}
		return ok(proto.RspSetPageSize)
	case proto.CmdPrintQuantity:
		f.copies = int(p.Data[0])<<8 | int(p.Data[1])
		return ok(proto.RspPrintQuantity)
	case proto.CmdPrintBitmapRow:
		row := int(p.Data[0])<<8 | int(p.Data[1])
		f.RowBytes[row] = append([]byte(nil), p.Data[6:]...)
		return proto.Packet{}, false
	case proto.CmdPrintBitmapRowIdx, proto.CmdPrintEmptyRow:
		return proto.Packet{}, false
	case proto.CmdPageEnd:
		f.printed = f.copies
		return ok(proto.RspPageEnd)
	case proto.CmdPrintStatus:
		return proto.Packet{Cmd: proto.RspPrintStatus, Data: []byte{byte(f.printed >> 8), byte(f.printed), 100, 100}}, true
	case proto.CmdPrintEnd:
		return ok(proto.RspPrintEnd)
	}
	return proto.Packet{Cmd: proto.RspNotSupported}, true
}
