package proto

import (
	"fmt"
	"strings"
)

// Connect results reported in RspConnect.
const (
	ConnectDisconnect     = 0
	ConnectConnected      = 1
	ConnectConnectedNew   = 2
	ConnectConnectedV3    = 3
	ConnectFirmwareErrors = 90
)

// ParseConnect returns the connect result code.
func ParseConnect(p Packet) (int, error) {
	if len(p.Data) < 1 {
		return 0, short(p, 1)
	}
	return int(p.Data[0]), nil
}

// StatusData is the response to CmdPrinterStatusData.
type StatusData struct {
	ProtocolVersion int
	SupportColor    bool
}

// ParseStatusData extracts the protocol version.
func ParseStatusData(p Packet) StatusData {
	var s StatusData
	if len(p.Data) >= 13 {
		s.SupportColor = p.Data[10] > 0
		n := int(p.Data[11])*100 + int(p.Data[12])
		switch {
		case n >= 302:
			s.ProtocolVersion = 5
		case n >= 300:
			s.ProtocolVersion = 4
		case n >= 204:
			s.ProtocolVersion = 3
		}
	}
	return s
}

// ParseModelID returns the model id from an InfoModelID response.
func ParseModelID(p Packet) (int, error) {
	switch len(p.Data) {
	case 1:
		return int(p.Data[0]) << 8, nil
	case 2:
		return readU16(p.Data), nil
	}
	return 0, fmt.Errorf("proto: model id: unexpected length %d", len(p.Data))
}

// ParseBattery returns the battery charge in percent.
func ParseBattery(p Packet) (int, error) {
	if len(p.Data) != 1 {
		return 0, fmt.Errorf("proto: battery: unexpected length %d", len(p.Data))
	}
	return batteryPercent(int(p.Data[0])), nil
}

// Some printers report battery as 0..4 bars instead of percent.
func batteryPercent(v int) int {
	if v <= 4 {
		return v * 25
	}
	return v
}

// ParseSerial returns the printer serial number.
func ParseSerial(p Packet) string {
	switch {
	case len(p.Data) >= 8:
		return string(p.Data)
	case len(p.Data) >= 4:
		return strings.ToUpper(fmt.Sprintf("%x", p.Data[:4]))
	}
	return ""
}

// ParseMAC returns the bluetooth address (sent little endian).
func ParseMAC(p Packet) string {
	parts := make([]string, len(p.Data))
	for i := range p.Data {
		parts[i] = fmt.Sprintf("%02X", p.Data[len(p.Data)-1-i])
	}
	return strings.Join(parts, ":")
}

// ParseVersion returns a software or hardware version.
func ParseVersion(p Packet) (string, error) {
	if len(p.Data) != 2 {
		return "", fmt.Errorf("proto: version: unexpected length %d", len(p.Data))
	}
	return fmt.Sprintf("%.2f", float64(p.Data[0])+float64(p.Data[1])/100), nil
}

// Heartbeat is the live printer state. Fields not reported by a model are
// nil.
type Heartbeat struct {
	LidClosed        *bool `json:"lid_closed,omitempty"`
	Battery          *int  `json:"battery,omitempty"`
	PaperInserted    *bool `json:"paper_inserted,omitempty"`
	PaperRfidSuccess *bool `json:"paper_rfid_success,omitempty"`
}

// Models whose lid flag is inverted in the Advanced1 heartbeat.
var invertedLidModels = map[int]bool{512: true, 514: true, 513: true, 2304: true, 1792: true, 3584: true, 5120: true, 2560: true, 3840: true, 4352: true, 272: true, 273: true, 274: true}

// ParseHeartbeat parses Advanced1 and Advanced2 heartbeat responses.
func ParseHeartbeat(p Packet, modelID int) (Heartbeat, error) {
	var h Heartbeat
	d := p.Data
	boolp := func(v bool) *bool { return &v }
	intp := func(v int) *int { v = batteryPercent(v); return &v }

	switch p.Cmd {
	case RspHeartbeatAdvanced1:
		switch len(d) {
		case 10: // D110
			h.LidClosed = boolp(d[8] == 0)
			h.Battery = intp(int(d[9]))
		case 13:
			h.LidClosed = boolp(d[9] == 0)
			h.Battery = intp(int(d[10]))
			h.PaperInserted = boolp(d[11] == 0)
			h.PaperRfidSuccess = boolp(d[12] != 0)
		case 19:
			h.LidClosed = boolp(d[15] == 0)
			h.Battery = intp(int(d[16]))
			h.PaperInserted = boolp(d[17] == 0)
			h.PaperRfidSuccess = boolp(d[18] != 0)
		case 20:
			h.PaperInserted = boolp(d[18] == 0)
			h.PaperRfidSuccess = boolp(d[19] != 0)
		default:
			return h, fmt.Errorf("proto: heartbeat: unexpected length %d", len(d))
		}
		if h.LidClosed != nil && invertedLidModels[modelID] {
			h.LidClosed = boolp(!*h.LidClosed)
		}
	case RspHeartbeatAdvanced2:
		if len(d) < 9 {
			return h, short(p, 9)
		}
		h.Battery = intp(int(d[2]))
		h.LidClosed = boolp(d[4] == 0)
		h.PaperInserted = boolp(d[5] == 0)
		h.PaperRfidSuccess = boolp(d[6] != 0)
	default:
		return h, fmt.Errorf("proto: heartbeat: unexpected response 0x%02x", p.Cmd)
	}
	return h, nil
}

// HeadInfo is the response to the PrinterInfo heartbeat.
type HeadInfo struct {
	HardwareVersion string
	SoftwareVersion string
	PrintheadWidth  int
	ResolutionClass int
	SupportsRFID    bool
}

// ParseHeadInfo parses a RspHeartbeatPrinterInfo packet.
func ParseHeadInfo(p Packet) (HeadInfo, error) {
	d := p.Data
	if len(d) != 10 {
		return HeadInfo{}, fmt.Errorf("proto: printer info heartbeat: unexpected length %d", len(d))
	}
	return HeadInfo{
		HardwareVersion: fmt.Sprintf("%.2f", float64(d[0])+float64(d[1])/100),
		SoftwareVersion: fmt.Sprintf("%.2f", float64(d[2])+float64(d[3])/100),
		PrintheadWidth:  readU16(d[4:6]),
		ResolutionClass: int(d[6]),
		SupportsRFID:    d[8] != 0,
	}, nil
}

// Rfid is the label roll information read from its NFC tag.
type Rfid struct {
	Present bool   `json:"present"`
	UUID    string `json:"uuid,omitempty"`
	Barcode string `json:"barcode,omitempty"`
	Serial  string `json:"serial,omitempty"`
	Total   int    `json:"total"`
	Used    int    `json:"used"`
	Type    int    `json:"type"`
}

// ParseRfid parses a RspRfidInfo packet. A one byte payload means no tag.
func ParseRfid(p Packet) (Rfid, error) {
	var r Rfid
	d := p.Data
	if len(d) <= 1 {
		return r, nil
	}
	rd := reader{b: d}
	r.Present = true
	r.UUID = fmt.Sprintf("%x", rd.bytes(8))
	r.Barcode = string(rd.bytes(int(rd.u8())))
	r.Serial = string(rd.bytes(int(rd.u8())))
	r.Total = rd.u16()
	r.Used = rd.u16()
	r.Type = int(rd.u8())
	if rd.err != nil {
		return Rfid{}, fmt.Errorf("proto: rfid: %w", rd.err)
	}
	return r, nil
}

// PaperInfo is the label geometry reported by newer printers.
type PaperInfo struct {
	Valid        bool    `json:"valid"`
	GapPx        int     `json:"gap_px"`
	HeightPx     int     `json:"height_px"`
	Type         int     `json:"type"`
	GapMM        float64 `json:"gap_mm"`
	HeightMM     float64 `json:"height_mm"`
	WidthPx      int     `json:"width_px"`
	WidthMM      float64 `json:"width_mm"`
	Direction    int     `json:"direction"`
	TailLengthPx int     `json:"tail_length_px"`
}

// ParsePaperInfo parses a RspGetPaperInfo packet. Only 18 byte payloads
// contain geometry.
func ParsePaperInfo(p Packet) PaperInfo {
	var pi PaperInfo
	if len(p.Data) != 18 {
		return pi
	}
	rd := reader{b: p.Data}
	pi.GapPx = rd.u16()
	pi.HeightPx = rd.u16()
	pi.Type = int(rd.u8())
	pi.GapMM = float64(rd.u16()) / 10
	pi.HeightMM = float64(rd.u16()) / 10
	pi.WidthPx = rd.u16()
	pi.WidthMM = float64(rd.u16()) / 10
	pi.Direction = int(rd.u8())
	pi.TailLengthPx = rd.u16()
	pi.Valid = rd.err == nil
	return pi
}

// PrintStatus is the response to CmdPrintStatus.
type PrintStatus struct {
	Page          int
	PrintProgress int
	FeedProgress  int
	Error         byte
}

// ParsePrintStatus parses a RspPrintStatus packet.
func ParsePrintStatus(p Packet) (PrintStatus, error) {
	d := p.Data
	if len(d) < 4 {
		return PrintStatus{}, short(p, 4)
	}
	s := PrintStatus{Page: readU16(d), PrintProgress: int(d[2]), FeedProgress: int(d[3])}
	if len(d) == 10 {
		s.Error = d[6]
	}
	return s, nil
}

// ParseBool parses single byte boolean answers (PageStart, PageEnd, ...).
func ParseBool(p Packet) bool {
	return len(p.Data) == 1 && p.Data[0] == 1
}

func short(p Packet, n int) error {
	return fmt.Errorf("proto: response 0x%02x too short (%d < %d)", p.Cmd, len(p.Data), n)
}

type reader struct {
	b   []byte
	off int
	err error
}

func (r *reader) bytes(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || r.off+n > len(r.b) {
		r.err = fmt.Errorf("read %d bytes at %d past end %d", n, r.off, len(r.b))
		return nil
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v
}

func (r *reader) u8() byte {
	b := r.bytes(1)
	if b == nil {
		return 0
	}
	return b[0]
}

func (r *reader) u16() int {
	b := r.bytes(2)
	if b == nil {
		return 0
	}
	return readU16(b)
}
