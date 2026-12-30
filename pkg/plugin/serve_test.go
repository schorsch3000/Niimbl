package plugin

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"
)

func testPlugin() Plugin {
	return Plugin{
		Manifest: Manifest{Name: "t", Flags: []Flag{{Name: "x", Type: TypeString}}},
		Render: func(req *RenderRequest) (image.Image, []string, error) {
			if req.String("x") == "fail" {
				return nil, nil, errors.New("boom")
			}
			return image.NewGray(image.Rect(0, 0, req.Label.WidthPx, req.Label.HeightPx)), []string{"w"}, nil
		},
		Complete: func(flag, prefix string) []Value { return []Value{{Value: flag + prefix}} },
	}
}

func TestDescribe(t *testing.T) {
	var out bytes.Buffer
	if code := run(testPlugin(), []string{"describe"}, nil, &out, &out); code != 0 {
		t.Fatal(code)
	}
	var m Manifest
	if err := json.Unmarshal(out.Bytes(), &m); err != nil || m.Protocol != ProtocolVersion || len(m.Flags) != 1 {
		t.Fatalf("%v %+v", err, m)
	}
}

func TestRender(t *testing.T) {
	req := `{"label":{"width_px":8,"height_px":4},"params":{"x":"ok"}}`
	var out bytes.Buffer
	run(testPlugin(), []string{"render"}, strings.NewReader(req), &out, &out)
	var resp RenderResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil || resp.Status != StatusOK {
		t.Fatalf("%v %+v", err, resp)
	}
	raw, _ := base64.StdEncoding.DecodeString(resp.Image)
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 8 || img.Bounds().Dy() != 4 {
		t.Fatalf("%v %v", err, img.Bounds())
	}

	out.Reset()
	run(testPlugin(), []string{"render"}, strings.NewReader(`{"params":{"x":"fail"}}`), &out, &out)
	_ = json.Unmarshal(out.Bytes(), &resp)
	if resp.Status != StatusError || resp.Message != "boom" {
		t.Fatalf("%+v", resp)
	}
}

func TestComplete(t *testing.T) {
	var out bytes.Buffer
	run(testPlugin(), []string{"complete", "font", "Go"}, nil, &out, &out)
	if strings.TrimSpace(out.String()) != `[{"value":"fontGo"}]` {
		t.Fatal(out.String())
	}
}
