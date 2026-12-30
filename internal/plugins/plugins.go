// Package plugins discovers and runs niimbl plugins.
package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

const prefix = "niimbl-"

// Plugin is a discovered plugin executable.
type Plugin struct {
	Name string
	Path string
	info os.FileInfo
}

// Dirs returns the directories searched for plugins, in priority order:
// extra dirs, the user plugin dir, the directory of the niimbl binary, and
// $PATH.
func Dirs(extra []string) []string {
	var dirs []string
	dirs = append(dirs, extra...)
	dirs = append(dirs, UserDir())
	if exe, err := os.Executable(); err == nil {
		if exe, err = filepath.EvalSymlinks(exe); err == nil {
			dirs = append(dirs, filepath.Dir(exe))
		}
	}
	dirs = append(dirs, filepath.SplitList(os.Getenv("PATH"))...)
	return dirs
}

// UserDir is $XDG_DATA_HOME/niimbl/plugins.
func UserDir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "niimbl", "plugins")
}

// Discover finds plugins. The first plugin found for a name wins.
func Discover(dirs []string) []Plugin {
	seen := map[string]bool{}
	var out []Plugin
	for _, d := range dirs {
		if d == "" {
			continue
		}
		ents, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range ents {
			n := e.Name()
			if !strings.HasPrefix(n, prefix) || len(n) == len(prefix) {
				continue
			}
			name := strings.TrimPrefix(n, prefix)
			if strings.ContainsAny(name, ". ") || seen[name] {
				continue // skip niimbl-foo.sh~ and the like
			}
			p := filepath.Join(d, n)
			fi, err := os.Stat(p)
			if err != nil || fi.IsDir() || fi.Mode()&0o111 == 0 {
				continue
			}
			seen[name] = true
			out = append(out, Plugin{Name: name, Path: p, info: fi})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (p Plugin) run(ctx context.Context, stdin io.Reader, stderr io.Writer, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, p.Path, args...)
	cmd.Stdin = stdin
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = stderr
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	return out.Bytes(), err
}

// Describe runs "describe" without using the cache.
func (p Plugin) Describe(ctx context.Context) (*plugin.Manifest, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var stderr bytes.Buffer
	out, err := p.run(ctx, nil, &stderr, "describe")
	if err != nil {
		return nil, fmt.Errorf("plugin %s: describe: %w: %s", p.Name, err, strings.TrimSpace(stderr.String()))
	}
	var m plugin.Manifest
	if err := json.Unmarshal(out, &m); err != nil {
		return nil, fmt.Errorf("plugin %s: invalid manifest: %w", p.Name, err)
	}
	if m.Protocol > plugin.ProtocolVersion {
		return nil, fmt.Errorf("plugin %s needs protocol v%d, niimbl speaks v%d", p.Name, m.Protocol, plugin.ProtocolVersion)
	}
	m.Name = p.Name
	return &m, nil
}

// Complete asks the plugin for dynamic completions.
func (p Plugin) Complete(ctx context.Context, flag, prefix string) []plugin.Value {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := p.run(ctx, nil, io.Discard, "complete", flag, prefix)
	if err != nil {
		return nil
	}
	var vals []plugin.Value
	_ = json.Unmarshal(out, &vals)
	return vals
}

// Render sends req and returns the response. stderr receives the plugin's
// log output.
func (p Plugin) Render(ctx context.Context, req *plugin.RenderRequest, stderr io.Writer) (*plugin.RenderResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	in, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	out, runErr := p.run(ctx, bytes.NewReader(in), stderr, "render")
	var resp plugin.RenderResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		if runErr != nil {
			return nil, fmt.Errorf("plugin %s failed: %w", p.Name, runErr)
		}
		return nil, fmt.Errorf("plugin %s: invalid response: %w", p.Name, err)
	}
	if resp.Status != plugin.StatusOK {
		msg := resp.Message
		if msg == "" {
			msg = "unknown error"
		}
		return &resp, errors.New(msg)
	}
	return &resp, nil
}
