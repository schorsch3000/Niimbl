//go:build unix

package preview

import (
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// supportsSixel sends a Primary Device Attributes query (ESC [ c) and
// checks for attribute 4 (sixel) in the reply. The reply is read with a
// short poll timeout so terminals that don't answer don't hang niimbl.
func supportsSixel(out *os.File) bool {
	in := os.Stdin
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return false
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return false
	}
	defer term.Restore(fd, state)

	if _, err := out.WriteString("\x1b[c"); err != nil {
		return false
	}
	var resp []byte
	deadline := time.Now().Add(300 * time.Millisecond)
	buf := make([]byte, 64)
	for time.Now().Before(deadline) {
		ms := int(time.Until(deadline).Milliseconds())
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, max(ms, 1))
		if err != nil || n == 0 {
			break
		}
		k, err := in.Read(buf)
		if err != nil || k == 0 {
			break
		}
		resp = append(resp, buf[:k]...)
		if strings.HasSuffix(string(resp), "c") {
			break
		}
	}
	// reply looks like ESC [ ? 62 ; 4 ; 22 c
	s := string(resp)
	i := strings.Index(s, "[?")
	if i < 0 {
		return false
	}
	for _, attr := range strings.Split(strings.TrimSuffix(s[i+2:], "c"), ";") {
		if attr == "4" {
			return true
		}
	}
	return false
}
