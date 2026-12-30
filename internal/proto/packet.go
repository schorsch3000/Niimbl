// Package proto implements the NIIMBOT wire protocol: packet framing,
// command ids and response parsers.
//
// The protocol knowledge here is based on the reverse engineering work done
// in niimbluelib (https://github.com/MultiMote/niimbluelib).
package proto

import (
	"bytes"
	"errors"
	"fmt"
)

var (
	head = []byte{0x55, 0x55}
	tail = []byte{0xaa, 0xaa}
)

// Packet is a single protocol frame:
//
//	55 55 CMD LEN DATA... XOR AA AA
//
// XOR is the xor of CMD, LEN and all DATA bytes.
type Packet struct {
	Cmd  byte
	Data []byte
}

func (p Packet) checksum() byte {
	c := p.Cmd ^ byte(len(p.Data))
	for _, b := range p.Data {
		c ^= b
	}
	return c
}

// Bytes encodes the packet. The Connect command is prefixed with 0x03,
// which the printer firmware expects.
func (p Packet) Bytes() []byte {
	if len(p.Data) > 0xff {
		panic(fmt.Sprintf("proto: packet data too large (%d bytes)", len(p.Data)))
	}
	out := make([]byte, 0, len(p.Data)+8)
	if p.Cmd == CmdConnect {
		out = append(out, 0x03)
	}
	out = append(out, head...)
	out = append(out, p.Cmd, byte(len(p.Data)))
	out = append(out, p.Data...)
	out = append(out, p.checksum())
	out = append(out, tail...)
	return out
}

func (p Packet) String() string {
	return fmt.Sprintf("cmd=0x%02x data=% x", p.Cmd, p.Data)
}

// ErrIncomplete is returned by Decoder when more bytes are needed.
var ErrIncomplete = errors.New("proto: incomplete packet")

// Decoder reassembles packets from a byte stream. BLE notifications may
// split or merge frames, so bytes are buffered until whole frames exist.
type Decoder struct {
	buf []byte
}

// Feed appends bytes and returns all complete packets. Garbage before a
// frame head is dropped.
func (d *Decoder) Feed(b []byte) ([]Packet, error) {
	d.buf = append(d.buf, b...)
	var out []Packet
	for {
		i := bytes.Index(d.buf, head)
		if i < 0 {
			// keep a trailing 0x55 in case the next chunk completes the head
			if len(d.buf) > 0 && d.buf[len(d.buf)-1] == 0x55 {
				d.buf = d.buf[len(d.buf)-1:]
			} else {
				d.buf = d.buf[:0]
			}
			return out, nil
		}
		d.buf = d.buf[i:]
		p, n, err := decodeOne(d.buf)
		if errors.Is(err, ErrIncomplete) {
			return out, nil
		}
		if err != nil {
			// skip this head and resync
			d.buf = d.buf[2:]
			continue
		}
		out = append(out, p)
		d.buf = d.buf[n:]
	}
}

// Decode parses exactly one packet from b.
func Decode(b []byte) (Packet, error) {
	p, n, err := decodeOne(b)
	if err != nil {
		return Packet{}, err
	}
	if n != len(b) {
		return Packet{}, fmt.Errorf("proto: %d trailing bytes", len(b)-n)
	}
	return p, nil
}

func decodeOne(b []byte) (Packet, int, error) {
	if len(b) < 4 {
		return Packet{}, 0, ErrIncomplete
	}
	if !bytes.Equal(b[:2], head) {
		return Packet{}, 0, errors.New("proto: invalid head")
	}
	n := int(b[3])
	total := 2 + 1 + 1 + n + 1 + 2
	if len(b) < total {
		return Packet{}, 0, ErrIncomplete
	}
	if !bytes.Equal(b[total-2:total], tail) {
		return Packet{}, 0, errors.New("proto: invalid tail")
	}
	p := Packet{Cmd: b[2], Data: append([]byte(nil), b[4:4+n]...)}
	if sum := b[4+n]; sum != p.checksum() {
		return Packet{}, 0, fmt.Errorf("proto: bad checksum 0x%02x, want 0x%02x", sum, p.checksum())
	}
	return p, total, nil
}

func u16(v int) []byte { return []byte{byte(v >> 8), byte(v)} }

func readU16(b []byte) int { return int(b[0])<<8 | int(b[1]) }
