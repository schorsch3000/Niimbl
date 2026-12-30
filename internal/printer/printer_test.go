package printer

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

func TestFakeRoundTrip(t *testing.T) {
	ctx := context.Background()
	f := NewFake()
	c := NewClient(f, nil)
	c.PacketInterval = 0
	p, err := Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if p.Info.Model != "D110" || p.Info.PrintheadPx != 96 || p.Info.Direction != "left" {
		t.Fatalf("info %+v", p.Info)
	}
	s, err := p.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s.Battery == nil || *s.Battery != 75 || s.LidClosed == nil || !*s.LidClosed {
		t.Fatalf("status %+v", s)
	}
	if s.Rfid == nil || s.Rfid.Total != 160 || s.Rfid.Used != 42 {
		t.Fatalf("rfid %+v", s.Rfid)
	}

	img := image.NewGray(image.Rect(0, 0, 320, 96))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	for x := 0; x < 320; x++ {
		img.SetGray(x, 0, color.Gray{0})
	}
	bm := proto.EncodeImage(img, p.Info.Direction)
	if err := p.Print(ctx, bm, PrintOptions{Copies: 2}); err != nil {
		t.Fatal(err)
	}
	if f.Rows != 320 {
		t.Fatalf("fake got %d rows", f.Rows)
	}
}

func TestFakeD110MV4Print(t *testing.T) {
	ctx := context.Background()
	f := NewFake()
	f.D110MV4 = true
	c := NewClient(f, nil)
	c.PacketInterval = 0
	p, err := Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if p.Info.Model != "D110_M" || p.Info.ProtocolVersion != 4 || p.task() != taskV4 {
		t.Fatalf("info %+v task %s", p.Info, p.task())
	}
	s, err := p.Status(ctx)
	if err != nil || s.Battery == nil || *s.Battery != 100 || !*s.LidClosed || !*s.PaperInserted {
		t.Fatalf("status %+v %v", s, err)
	}
	img := image.NewGray(image.Rect(0, 0, 320, 96))
	if err := p.Print(ctx, proto.EncodeImage(img, p.Info.Direction), PrintOptions{Copies: 2}); err != nil {
		t.Fatal(err)
	}
	var start, size proto.Packet
	for _, pk := range f.Sent {
		switch pk.Cmd {
		case proto.CmdPrintStart:
			start = pk
		case proto.CmdSetPageSize:
			size = pk
		}
	}
	if len(start.Data) != 9 || start.Data[1] != 2 || len(size.Data) != 13 || size.Data[5] != 2 {
		t.Fatalf("start % x, page size % x", start.Data, size.Data)
	}
}

func TestFakeSettings(t *testing.T) {
	ctx := context.Background()
	c := NewClient(NewFake(), nil)
	c.PacketInterval = 0
	p, err := Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SetSound(ctx, proto.SoundPower, false); err != nil {
		t.Fatal(err)
	}
	if on, err := p.Sound(ctx, proto.SoundPower); err != nil || on {
		t.Fatalf("power sound %v %v", on, err)
	}
	if err := p.SetAutoShutdown(ctx, 4); err != nil {
		t.Fatal(err)
	}
	if v, err := p.AutoShutdown(ctx); err != nil || v != 4 {
		t.Fatalf("auto shutdown %d %v", v, err)
	}
	if err := p.SetAutoShutdown(ctx, 5); err == nil {
		t.Fatal("level 5 accepted")
	}
}
