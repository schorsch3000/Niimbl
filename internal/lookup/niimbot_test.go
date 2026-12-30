package lookup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNiimbot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("niimbot-user-agent") == "" {
			t.Error("missing niimbot-user-agent")
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch body["oneCode"] {
		case "01222281":
			w.Write([]byte(`{"code":1,"data":{"barcode":"01222281","name":"T12*40-160白色B款","width":40,"height":12,
				"names":[{"languageCode":"en","name":"T12*40-155WHITE"}]}}`))
		default:
			w.Write([]byte(`{"code":1,"status_code":1,"message":"成功"}`))
		}
	}))
	defer srv.Close()
	URL = srv.URL

	l, err := Niimbot(context.Background(), "01222281")
	if err != nil || l.Width != 40 || l.Height != 12 || l.Name != "T12*40-155WHITE" {
		t.Fatalf("%+v %v", l, err)
	}
	if _, err := Niimbot(context.Background(), "99999999"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("got %v", err)
	}
}
