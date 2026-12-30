package proto

import (
	"encoding/hex"
	"image"
	"image/color"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDecodeBattery(t *testing.T) {
	p, err := Decode(mustHex(t, "55554a01044faaaa"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Cmd != 0x4a {
		t.Fatalf("cmd = %x", p.Cmd)
	}
	v, err := ParseBattery(p)
	if err != nil || v != 100 {
		t.Fatalf("battery = %d, %v", v, err)
	}
}

func TestDecoderSplitAndMerged(t *testing.T) {
	var d Decoder
	stream := mustHex(t, "55554a01044faaaa5555f60101f6aaaa")
	var got []Packet
	for _, b := range stream {
		ps, err := d.Feed([]byte{b})
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, ps...)
	}
	if len(got) != 2 || got[0].Cmd != 0x4a || got[1].Cmd != 0xf6 {
		t.Fatalf("got %v", got)
	}
}

func TestConnectPrefix(t *testing.T) {
	b := Connect().Bytes()
	if hex.EncodeToString(b) != "035555c10101c1aaaa" {
		t.Fatalf("got %x", b)
	}
}

func TestIndexedRow(t *testing.T) {
	// from niimbluelib: 5555 83 0e 007e 000400 01 0027 0028 0029 002a fa aaaa
	data := make([]byte, 12)
	for _, px := range []int{0x27, 0x28, 0x29, 0x2a} {
		data[px/8] |= 0x80 >> (px % 8)
	}
	got := hex.EncodeToString(BitmapRow(0x7e, 1, data, 0).Bytes())
	want := "5555" + "83" + "0e" + "007e" + "000400" + "01" + "0027" + "0028" + "0029" + "002a" + "fa" + "aaaa"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestEncodeImageLeftRotation(t *testing.T) {
	// 3 wide, 8 high; one black pixel at top-left.
	img := image.NewGray(image.Rect(0, 0, 3, 8))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	img.SetGray(0, 0, color.Gray{0})
	bm := EncodeImage(img, "left")
	if bm.Rows != 3 || bm.Cols != 8 {
		t.Fatalf("size %dx%d", bm.Rows, bm.Cols)
	}
	// rotated clockwise: top-left ends up at the end of the first row
	if bm.Data[0][0] != 0x01 || bm.Data[1][0] != 0 {
		t.Fatalf("data %x", bm.Data)
	}
}

func TestPacketsMergeRepeats(t *testing.T) {
	bm := Bitmap{Rows: 300, Cols: 8, Data: make([][]byte, 300)}
	for i := range bm.Data {
		bm.Data[i] = []byte{0}
	}
	ps := bm.Packets(96)
	if len(ps) != 2 || ps[0].Cmd != CmdPrintEmptyRow || ps[0].Data[2] != 255 || ps[1].Data[2] != 45 {
		t.Fatalf("got %v", ps)
	}
}

func TestParseRfid(t *testing.T) {
	d := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	d = append(d, 4, '1', '2', '3', '4')
	d = append(d, 2, 'S', 'N')
	d = append(d, 0, 200, 0, 15, LabelWithGaps)
	r, err := ParseRfid(Packet{RspRfidInfo, d})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Present || r.Barcode != "1234" || r.Serial != "SN" || r.Total != 200 || r.Used != 15 || r.Type != 1 {
		t.Fatalf("got %+v", r)
	}
	r, _ = ParseRfid(Packet{RspRfidInfo, []byte{0}})
	if r.Present {
		t.Fatal("expected no tag")
	}
}
