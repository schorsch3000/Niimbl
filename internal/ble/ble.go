// Package ble provides the Bluetooth Low Energy transport, using BlueZ
// through tinygo.org/x/bluetooth.
package ble

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

// ServiceUUID is the NIIMBOT data service.
const ServiceUUID = "e7810a71-73ae-499d-8c15-faa9aef0c3f2"

// CharUUID is the data characteristic (notify + write without response)
// seen on D110 and B1 printers. Other characteristics are tried if absent.
const CharUUID = "bef8d6c9-9c21-4c9e-b632-bd58c1009f9f"

// Device is a printer found while scanning.
type Device struct {
	Name    string
	Address string
	RSSI    int16
}

var (
	enableOnce sync.Once
	enableErr  error
)

func adapter() (*bluetooth.Adapter, error) {
	a := bluetooth.DefaultAdapter
	enableOnce.Do(func() { enableErr = a.Enable() })
	if enableErr != nil {
		return nil, fmt.Errorf("bluetooth adapter: %w (is bluetoothd running and the adapter powered on?)", enableErr)
	}
	return a, nil
}

// Known NIIMBOT name prefixes. Printers advertise names like "D110-G123...".
var namePrefixes = []string{"A", "B", "C", "D", "E", "F", "H", "J", "K", "M", "N", "P", "S", "T", "Z"}

func looksLikePrinter(r bluetooth.ScanResult) bool {
	svc, err := bluetooth.ParseUUID(ServiceUUID)
	if err == nil && r.HasServiceUUID(svc) {
		return true
	}
	name := r.LocalName()
	if name == "" || !strings.Contains(name, "-") {
		return false
	}
	for _, p := range namePrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// Scan reports printers until ctx is done. The callback is called once per
// device.
func Scan(ctx context.Context, found func(Device)) error {
	a, err := adapter()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	done := make(chan error, 1)
	go func() {
		done <- a.Scan(func(_ *bluetooth.Adapter, r bluetooth.ScanResult) {
			addr := r.Address.String()
			if seen[addr] || !looksLikePrinter(r) {
				return
			}
			seen[addr] = true
			found(Device{Name: r.LocalName(), Address: addr, RSSI: r.RSSI})
		})
	}()
	select {
	case <-ctx.Done():
		_ = a.StopScan()
		<-done
		return nil
	case err := <-done:
		return err
	}
}

// find scans until a device matching addr (MAC) or name is seen. BlueZ
// only connects to devices it has seen in a scan.
func find(ctx context.Context, target string) (bluetooth.Address, string, error) {
	a, err := adapter()
	if err != nil {
		return bluetooth.Address{}, "", err
	}
	var (
		res  bluetooth.Address
		name string
		ok   bool
	)
	done := make(chan error, 1)
	go func() {
		done <- a.Scan(func(a *bluetooth.Adapter, r bluetooth.ScanResult) {
			if strings.EqualFold(r.Address.String(), target) || (r.LocalName() != "" && strings.EqualFold(r.LocalName(), target)) {
				res, name, ok = r.Address, r.LocalName(), true
				_ = a.StopScan()
			}
		})
	}()
	select {
	case <-ctx.Done():
		_ = a.StopScan()
		<-done
		return res, "", fmt.Errorf("printer %s not found (is it on and in range?)", target)
	case err := <-done:
		if err != nil {
			return res, "", err
		}
		if !ok {
			return res, "", fmt.Errorf("printer %s not found", target)
		}
		return res, name, nil
	}
}

// Conn is a connected printer channel. It implements printer.Transport.
type Conn struct {
	Name   string
	dev    bluetooth.Device
	ch     bluetooth.DeviceCharacteristic
	mtu    int
	recvMu sync.Mutex
	recv   func([]byte)
}

// Connect finds and connects to the printer with the given MAC address or
// advertised name.
func Connect(ctx context.Context, target string) (*Conn, error) {
	a, err := adapter()
	if err != nil {
		return nil, err
	}
	addr, name, err := find(ctx, target)
	if err != nil {
		return nil, err
	}

	// Adapter.Connect has no timeout of its own on Linux.
	type result struct {
		dev bluetooth.Device
		err error
	}
	rc := make(chan result, 1)
	go func() {
		d, err := a.Connect(addr, bluetooth.ConnectionParams{})
		rc <- result{d, err}
	}()
	var dev bluetooth.Device
	select {
	case r := <-rc:
		if r.err != nil {
			return nil, fmt.Errorf("connect %s: %w", target, r.err)
		}
		dev = r.dev
	case <-ctx.Done():
		go func() {
			if r := <-rc; r.err == nil {
				_ = r.dev.Disconnect()
			}
		}()
		return nil, fmt.Errorf("connect %s: %w", target, ctx.Err())
	}

	c := &Conn{Name: name, dev: dev}
	if err := c.setup(); err != nil {
		_ = dev.Disconnect()
		return nil, err
	}
	return c, nil
}

// setup finds the data characteristic. The known UUID is preferred;
// otherwise the first vendor characteristic accepting notifications is
// used, similar to niimbluelib's notify + write-without-response search.
func (c *Conn) setup() error {
	svcs, err := c.dev.DiscoverServices(nil)
	if err != nil {
		return fmt.Errorf("discover services: %w", err)
	}
	var candidates []bluetooth.DeviceCharacteristic
	for _, s := range svcs {
		if strings.HasPrefix(s.UUID().String(), "0000") && strings.HasSuffix(s.UUID().String(), "-0000-1000-8000-00805f9b34fb") {
			continue // skip standard SIG services
		}
		chars, err := s.DiscoverCharacteristics(nil)
		if err != nil {
			continue
		}
		for _, ch := range chars {
			if strings.EqualFold(ch.UUID().String(), CharUUID) {
				candidates = append([]bluetooth.DeviceCharacteristic{ch}, candidates...)
			} else {
				candidates = append(candidates, ch)
			}
		}
	}
	for _, ch := range candidates {
		if err := ch.EnableNotifications(c.onNotify); err != nil {
			continue
		}
		c.ch = ch
		c.mtu = 20
		if m, err := ch.GetMTU(); err == nil && m > 3 {
			c.mtu = int(m) - 3
		}
		return nil
	}
	return errors.New("printer data channel not found")
}

func (c *Conn) onNotify(b []byte) {
	c.recvMu.Lock()
	fn := c.recv
	c.recvMu.Unlock()
	if fn != nil {
		fn(append([]byte(nil), b...))
	}
}

func (c *Conn) SetReceiver(fn func([]byte)) {
	c.recvMu.Lock()
	c.recv = fn
	c.recvMu.Unlock()
}

// Write sends b, split into MTU sized chunks.
func (c *Conn) Write(b []byte) error {
	for len(b) > 0 {
		n := min(len(b), c.mtu)
		if _, err := c.ch.WriteWithoutResponse(b[:n]); err != nil {
			return err
		}
		b = b[n:]
		if len(b) > 0 {
			time.Sleep(2 * time.Millisecond)
		}
	}
	return nil
}

func (c *Conn) Close() error { return c.dev.Disconnect() }
