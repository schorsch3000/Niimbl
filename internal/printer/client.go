// Package printer talks to a NIIMBOT printer over an abstract byte
// transport (BLE in practice).
package printer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/schorsch3000/Niimbl/internal/proto"
)

// Transport moves raw bytes to and from the printer.
type Transport interface {
	// Write sends one chunk of bytes.
	Write(b []byte) error
	// SetReceiver registers the callback for incoming bytes. It is called
	// once, before any Write.
	SetReceiver(func(b []byte))
	Close() error
}

// ErrNotSupported is returned when the printer answers with "not supported".
var ErrNotSupported = errors.New("printer: command not supported")

// DefaultTimeout is the response timeout for ordinary requests.
const DefaultTimeout = time.Second

// Client sends requests and matches responses.
type Client struct {
	t   Transport
	log *slog.Logger

	// Interval between writes. The firmware drops packets sent too fast.
	PacketInterval time.Duration

	mu      sync.Mutex // serializes request/response exchanges
	dec     proto.Decoder
	in      chan proto.Packet
	decMu   sync.Mutex
	lastTx  time.Time
	closed  chan struct{}
	closeMu sync.Once

	// Trace, when set, receives every packet sent and received.
	Trace func(dir string, p proto.Packet)
}

// NewClient wraps a transport.
func NewClient(t Transport, log *slog.Logger) *Client {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	c := &Client{
		t:              t,
		log:            log,
		PacketInterval: 10 * time.Millisecond,
		in:             make(chan proto.Packet, 64),
		closed:         make(chan struct{}),
	}
	t.SetReceiver(c.receive)
	return c
}

func (c *Client) receive(b []byte) {
	c.decMu.Lock()
	ps, _ := c.dec.Feed(b)
	c.decMu.Unlock()
	for _, p := range ps {
		if c.Trace != nil {
			c.Trace("rx", p)
		}
		select {
		case c.in <- p:
		default:
			c.log.Warn("dropping packet, receive buffer full", "packet", p)
		}
	}
}

// Close closes the transport.
func (c *Client) Close() error {
	var err error
	c.closeMu.Do(func() {
		close(c.closed)
		err = c.t.Close()
	})
	return err
}

func (c *Client) write(p proto.Packet) error {
	if d := c.PacketInterval - time.Since(c.lastTx); d > 0 {
		time.Sleep(d)
	}
	if c.Trace != nil {
		c.Trace("tx", p)
	}
	err := c.t.Write(p.Bytes())
	c.lastTx = time.Now()
	return err
}

// Send writes a packet without waiting for a response.
func (c *Client) Send(p proto.Packet) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.write(p)
}

// Request sends p and waits for one of its response ids.
func (c *Client) Request(ctx context.Context, p proto.Packet, timeout time.Duration) (proto.Packet, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.request(ctx, p, timeout)
}

func (c *Client) request(ctx context.Context, p proto.Packet, timeout time.Duration) (proto.Packet, error) {
	want := proto.ResponsesFor(p)
	if want == nil {
		return proto.Packet{}, c.write(p)
	}
	// drop stale packets from earlier exchanges
	for len(c.in) > 0 {
		<-c.in
	}
	if err := c.write(p); err != nil {
		return proto.Packet{}, err
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case r := <-c.in:
			switch {
			case r.Cmd == proto.RspPrintError && len(r.Data) == 1:
				return r, proto.PrintError{Code: r.Data[0]}
			case r.Cmd == proto.RspNotSupported:
				return r, ErrNotSupported
			case len(want) == 0 || slices.Contains(want, r.Cmd):
				return r, nil
			}
			c.log.Debug("ignoring unexpected packet", "packet", r, "waiting_for", fmt.Sprintf("% x", want))
		case <-timer.C:
			return proto.Packet{}, fmt.Errorf("printer: timeout waiting for response to 0x%02x", p.Cmd)
		case <-ctx.Done():
			return proto.Packet{}, ctx.Err()
		case <-c.closed:
			return proto.Packet{}, errors.New("printer: connection closed")
		}
	}
}
