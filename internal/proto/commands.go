package proto

// Request command ids (client to printer).
const (
	CmdConnect           byte = 0xc1 // packet is prefixed with 0x03
	CmdGetPaperInfo      byte = 0x59
	CmdHeartbeat         byte = 0xdc
	CmdPageStart         byte = 0x03
	CmdPageEnd           byte = 0xe3
	CmdPrintBitmapRow    byte = 0x85
	CmdPrintBitmapRowIdx byte = 0x83 // used when a row has <= 6 black pixels
	CmdPrintClear        byte = 0x20
	CmdPrintEmptyRow     byte = 0x84
	CmdPrintEnd          byte = 0xf3
	CmdPrinterInfo       byte = 0x40
	CmdPrinterStatusData byte = 0xa5
	CmdPrintQuantity     byte = 0x15
	CmdPrintStart        byte = 0x01
	CmdPrintStatus       byte = 0xa3
	CmdRfidInfo          byte = 0x1a
	CmdSetDensity        byte = 0x21
	CmdSetLabelType      byte = 0x23
	CmdSetPageSize       byte = 0x13
	CmdPrinterCheckLine  byte = 0x86
	CmdGetCapabilities   byte = 0xaf
	CmdCancelPrint       byte = 0xda
	CmdSoundSettings     byte = 0x58
	CmdSetAutoShutdown   byte = 0x27
)

// Response command ids (printer to client).
const (
	RspNotSupported         byte = 0x00
	RspConnect              byte = 0xc2
	RspGetPaperInfo         byte = 0x69
	RspHeartbeatAdvanced1   byte = 0xdd
	RspHeartbeatBasic       byte = 0xde
	RspHeartbeatPrinterInfo byte = 0xdf
	RspHeartbeatAdvanced2   byte = 0xd9
	RspPageStart            byte = 0x04
	RspPageEnd              byte = 0xe4
	RspPrintClear           byte = 0x30
	RspPrintEnd             byte = 0xf4
	RspPrinterCheckLine     byte = 0xd3
	RspPrinterStatusData    byte = 0xb5
	RspPrintError           byte = 0xdb
	RspPrintQuantity        byte = 0x16
	RspPrintStart           byte = 0x02
	RspPrintStatus          byte = 0xb3
	RspRfidInfo             byte = 0x1b
	RspSetDensity           byte = 0x31
	RspSetLabelType         byte = 0x33
	RspSetPageSize          byte = 0x14
	RspCapabilities         byte = 0xbf
	RspCancelPrint          byte = 0xd0
	RspResetTimeout         byte = 0xc6
	RspPageIndex            byte = 0xe0
	RspSoundSettings        byte = 0x68
	RspSetAutoShutdown      byte = 0x37
)

// PrinterInfo request keys (payload of CmdPrinterInfo). The response
// command id is 0x40 + key.
const (
	InfoDensity          byte = 1
	InfoSpeed            byte = 2
	InfoLabelType        byte = 3
	InfoLanguage         byte = 6
	InfoAutoShutdownTime byte = 7
	InfoModelID          byte = 8
	InfoSoftwareVersion  byte = 9
	InfoBattery          byte = 10
	InfoSerialNumber     byte = 11
	InfoHardwareVersion  byte = 12
	InfoBluetoothAddress byte = 13
	InfoPrintMode        byte = 14
	InfoArea             byte = 15
)

// Heartbeat variants (payload of CmdHeartbeat).
const (
	HeartbeatAdvanced1   byte = 1
	HeartbeatBasic       byte = 2
	HeartbeatPrinterInfo byte = 3
	HeartbeatAdvanced2   byte = 4
)

// ResponsesFor lists the response ids that answer a request. A nil result
// means the request is one-way (no answer expected).
func ResponsesFor(p Packet) []byte {
	switch p.Cmd {
	case CmdPrintBitmapRow, CmdPrintBitmapRowIdx, CmdPrintEmptyRow:
		return nil
	case CmdConnect:
		return []byte{RspConnect}
	case CmdGetPaperInfo:
		return []byte{RspGetPaperInfo}
	case CmdHeartbeat:
		return []byte{RspHeartbeatAdvanced1, RspHeartbeatBasic, RspHeartbeatPrinterInfo, RspHeartbeatAdvanced2}
	case CmdPageStart:
		return []byte{RspPageStart}
	case CmdPageEnd:
		return []byte{RspPageEnd}
	case CmdPrintClear:
		return []byte{RspPrintClear}
	case CmdPrintEnd:
		return []byte{RspPrintEnd}
	case CmdPrinterInfo:
		if len(p.Data) > 0 {
			return []byte{0x40 + p.Data[0]}
		}
		return []byte{}
	case CmdPrinterStatusData:
		return []byte{RspPrinterStatusData}
	case CmdPrintQuantity:
		return []byte{RspPrintQuantity}
	case CmdPrintStart:
		return []byte{RspPrintStart}
	case CmdPrintStatus:
		return []byte{RspPrintStatus}
	case CmdRfidInfo:
		return []byte{RspRfidInfo}
	case CmdSetDensity:
		return []byte{RspSetDensity}
	case CmdSetLabelType:
		return []byte{RspSetLabelType}
	case CmdSetPageSize:
		return []byte{RspSetPageSize}
	case CmdPrinterCheckLine:
		return []byte{RspPrinterCheckLine}
	case CmdGetCapabilities:
		return []byte{RspCapabilities}
	case CmdCancelPrint:
		return []byte{RspCancelPrint}
	case CmdSoundSettings:
		return []byte{RspSoundSettings}
	case CmdSetAutoShutdown:
		return []byte{RspSetAutoShutdown}
	}
	// unknown: accept any response
	return []byte{}
}

// Label types, sent with CmdSetLabelType and reported by RFID.
const (
	LabelInvalid        = 0
	LabelWithGaps       = 1
	LabelBlack          = 2
	LabelContinuous     = 3
	LabelPerforated     = 4
	LabelTransparent    = 5
	LabelPvcTag         = 6
	LabelBlackMarkGap   = 10
	LabelHeatShrinkTube = 11
)

// LabelTypeName returns a human readable label type.
func LabelTypeName(t int) string {
	switch t {
	case LabelWithGaps:
		return "with-gaps"
	case LabelBlack:
		return "black"
	case LabelContinuous:
		return "continuous"
	case LabelPerforated:
		return "perforated"
	case LabelTransparent:
		return "transparent"
	case LabelPvcTag:
		return "pvc-tag"
	case LabelBlackMarkGap:
		return "black-mark-gap"
	case LabelHeatShrinkTube:
		return "heat-shrink-tube"
	}
	return "unknown"
}

var printErrors = map[byte]string{
	0x01: "cover open",
	0x02: "no paper",
	0x03: "low battery",
	0x04: "battery exception",
	0x05: "user cancel",
	0x06: "data error",
	0x07: "overheat",
	0x08: "paper out exception",
	0x09: "printer busy",
	0x0a: "no printer head",
	0x0b: "temperature low",
	0x0c: "printer head loose",
	0x0d: "no ribbon",
	0x0e: "wrong ribbon",
	0x0f: "used ribbon",
	0x10: "wrong paper",
	0x11: "set paper fail",
	0x12: "set print mode fail",
	0x13: "set print density fail",
	0x14: "write rfid fail",
	0x15: "set margin fail",
	0x16: "communication exception",
	0x17: "disconnect",
	0x18: "canvas parameter error",
	0x19: "rotation parameter exception",
	0x1a: "json parameter exception",
	0x1b: "abnormal paper output",
	0x1c: "check paper",
	0x1d: "rfid tag not written",
	0x1e: "density not supported",
	0x1f: "print mode not supported",
	0x20: "label material error",
	0x21: "label material not supported",
	0x22: "rfid writing not supported",
	0x32: "illegal page",
	0x33: "illegal ribbon page",
	0x34: "receive data timeout",
	0x35: "non dedicated ribbon",
}

// PrintError is reported by the printer with RspPrintError or inside a
// print status response.
type PrintError struct{ Code byte }

func (e PrintError) Error() string {
	if s, ok := printErrors[e.Code]; ok {
		return "printer error: " + s
	}
	return "printer error: unknown code " + hexByte(e.Code)
}

func hexByte(b byte) string {
	const digits = "0123456789abcdef"
	return "0x" + string([]byte{digits[b>>4], digits[b&0xf]})
}
