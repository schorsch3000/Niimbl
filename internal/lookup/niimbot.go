// Package lookup resolves label roll barcodes to label sizes using
// NIIMBOT's public label database. The endpoint is undocumented (found by
// observing the official app) and may change.
package lookup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// URL of the NIIMBOT label database endpoint.
var URL = "https://print.niimbot.com/api/template/getCloudTemplateByOneCode"

// ErrUnknown means the database has no entry for the barcode.
var ErrUnknown = errors.New("barcode not in NIIMBOT's label database")

// Label is a roll as described by NIIMBOT.
type Label struct {
	Barcode string
	Name    string  // product name, e.g. "T12*40-160WHITE"
	Width   float64 // mm
	Height  float64 // mm
}

type response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *struct {
		Barcode string  `json:"barcode"`
		Name    string  `json:"name"`
		Width   float64 `json:"width"`
		Height  float64 `json:"height"`
		Names   []struct {
			LanguageCode string `json:"languageCode"`
			Name         string `json:"name"`
		} `json:"names"`
	} `json:"data"`
}

// Niimbot looks up barcode.
func Niimbot(ctx context.Context, barcode string) (Label, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	body, _ := json.Marshal(map[string]string{"oneCode": barcode})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, URL, bytes.NewReader(body))
	if err != nil {
		return Label{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("niimbot-user-agent", "AppVersionName/999.0.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Label{}, fmt.Errorf("label lookup: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Label{}, fmt.Errorf("label lookup: HTTP %s", resp.Status)
	}
	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Label{}, fmt.Errorf("label lookup: invalid response: %w", err)
	}
	if r.Data == nil || r.Data.Width <= 0 || r.Data.Height <= 0 {
		if r.Code != 1 && r.Message != "" {
			return Label{}, fmt.Errorf("label lookup: %s", r.Message)
		}
		return Label{}, ErrUnknown
	}
	l := Label{Barcode: barcode, Name: r.Data.Name, Width: r.Data.Width, Height: r.Data.Height}
	for _, n := range r.Data.Names {
		if n.LanguageCode == "en" && n.Name != "" {
			l.Name = n.Name
		}
	}
	return l, nil
}
