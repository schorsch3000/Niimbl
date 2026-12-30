package proto

// Packet constructors for requests.

func Connect() Packet               { return Packet{CmdConnect, []byte{1}} }
func StatusDataReq() Packet         { return Packet{CmdPrinterStatusData, []byte{1}} }
func Info(key byte) Packet          { return Packet{CmdPrinterInfo, []byte{key}} }
func HeartbeatReq(kind byte) Packet { return Packet{CmdHeartbeat, []byte{kind}} }
func RfidReq() Packet               { return Packet{CmdRfidInfo, []byte{1}} }
func PaperInfoReq() Packet          { return Packet{CmdGetPaperInfo, []byte{1}} }
func SetDensity(v int) Packet       { return Packet{CmdSetDensity, []byte{byte(v)}} }
func SetLabelType(v int) Packet     { return Packet{CmdSetLabelType, []byte{byte(v)}} }
func PrintStart() Packet            { return Packet{CmdPrintStart, []byte{1}} }
func PrintClear() Packet            { return Packet{CmdPrintClear, []byte{1}} }
func PageStart() Packet             { return Packet{CmdPageStart, []byte{1}} }
func PageEnd() Packet               { return Packet{CmdPageEnd, []byte{1}} }
func PrintEnd() Packet              { return Packet{CmdPrintEnd, []byte{1}} }
func PrintStatusReq() Packet        { return Packet{CmdPrintStatus, []byte{1}} }
func PrintQuantity(n int) Packet    { return Packet{CmdPrintQuantity, u16(n)} }
func CheckLine(row int) Packet      { return Packet{CmdPrinterCheckLine, append(u16(row), 1)} }
func EmptyRows(row, n int) Packet   { return Packet{CmdPrintEmptyRow, append(u16(row), byte(n))} }

// SetPageSize sends the 4 byte variant (rows, cols) used by the D110.
func SetPageSize(rows, cols int) Packet {
	return Packet{CmdSetPageSize, append(u16(rows), u16(cols)...)}
}

// BitmapRow encodes one row of 1-bit pixels (MSB first, 1 = black), repeated
// n times. headPx is the printhead width in pixels and controls the black
// pixel count section. Rows with at most 6 black pixels use the indexed
// encoding, as the official app does.
func BitmapRow(row, n int, data []byte, headPx int) Packet {
	counts, total := pixelCounts(data, headPx)
	if total <= 6 {
		d := append(u16(row), counts[:]...)
		d = append(d, byte(n))
		for i, b := range data {
			for bit := 0; bit < 8; bit++ {
				if b&(0x80>>bit) != 0 {
					d = append(d, u16(i*8+bit)...)
				}
			}
		}
		return Packet{CmdPrintBitmapRowIdx, d}
	}
	d := append(u16(row), counts[:]...)
	d = append(d, byte(n))
	d = append(d, data...)
	return Packet{CmdPrintBitmapRow, d}
}

// pixelCounts computes the 3 byte "black pixel count" field. When the row
// fits in three printhead chunks, each byte holds the count of one chunk;
// otherwise the total is sent as [0, lo, hi].
func pixelCounts(data []byte, headPx int) ([3]byte, int) {
	var parts [3]int
	total := 0
	chunk := headPx / 8 / 3
	split := chunk > 0 && len(data) <= chunk*3
	for i, b := range data {
		for bit := 0; bit < 8; bit++ {
			if b&(1<<bit) == 0 {
				continue
			}
			total++
			if split {
				parts[i/chunk]++
			}
		}
	}
	if split {
		return [3]byte{byte(parts[0]), byte(parts[1]), byte(parts[2])}, total
	}
	return [3]byte{0, byte(total), byte(total >> 8)}, total
}

// PrintStart7b declares the total page count (B1 style print task).
func PrintStart7b(pages int) Packet {
	return Packet{CmdPrintStart, append(u16(pages), 0, 0, 0, 0, 0)}
}

// SetPageSize6b sends rows, cols and copies (B1 style print task).
func SetPageSize6b(rows, cols, copies int) Packet {
	d := append(u16(rows), u16(cols)...)
	return Packet{CmdSetPageSize, append(d, u16(copies)...)}
}

// PrintStart9b declares total pages, page color (0 = single color) and
// speed (0 = quality, 1 = speed). First seen on D110_M with protocol v4.
func PrintStart9b(pages, color, speed int) Packet {
	return Packet{CmdPrintStart, append(u16(pages), 0, 0, 0, 0, byte(color), byte(speed), 0)}
}

// SetPageSize13b sends rows, cols and copies with no cutting and no
// template id (protocol v4 print task).
func SetPageSize13b(rows, cols, copies int) Packet {
	d := append(u16(rows), u16(cols)...)
	d = append(d, u16(copies)...)
	d = append(d, 0, 0) // cut height
	d = append(d, 0)    // cut type
	d = append(d, 0)
	d = append(d, 0)    // send all
	d = append(d, 0, 0) // part height
	return Packet{CmdSetPageSize, d}
}

// Sound setting items.
const (
	SoundConnection = 1 // beep when a device connects
	SoundPower      = 2 // beep on power on and off
)

// GetSound queries a sound setting.
func GetSound(item int) Packet { return Packet{CmdSoundSettings, []byte{2, byte(item), 1}} }

// SetSound turns a sound on or off.
func SetSound(item int, on bool) Packet {
	v := byte(0)
	if on {
		v = 1
	}
	return Packet{CmdSoundSettings, []byte{1, byte(item), v}}
}

// SetAutoShutdown sets the auto shutdown level (1-4; meaning is model
// specific, see AutoShutdownLevels).
func SetAutoShutdown(level int) Packet { return Packet{CmdSetAutoShutdown, []byte{byte(level)}} }

// AutoShutdownLevels describes the auto shutdown levels.
var AutoShutdownLevels = []string{1: "15 minutes on most models", 2: "30 minutes on most models", 3: "45 or 60 minutes, depending on model", 4: "60 minutes or never, depending on model"}
