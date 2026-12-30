// Package cli implements the niimbl command line.
package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/config"
	"github.com/schorsch3000/Niimbl/internal/plugins"
)

// Version is set at build time with -ldflags "-X github.com/schorsch3000/Niimbl/internal/cli.Version=...".
var Version = "dev"

type app struct {
	cfgPath string
	cfg     *config.Config
	log     *slog.Logger
	cache   *plugins.Cache
	verbose bool
	trace   bool
	timeout time.Duration
	stdout  io.Writer
	stderr  io.Writer
}

// Main runs niimbl and returns the exit code.
func Main() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a := &app{stdout: os.Stdout, stderr: os.Stderr}
	root := a.rootCmd()
	err := root.ExecuteContext(ctx)
	if a.cache != nil {
		_ = a.cache.Save()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "niimbl:", err)
		return 1
	}
	return 0
}

func (a *app) rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "niimbl",
		Short: "Print labels on NIIMBOT printers",
		Long: `niimbl talks to NIIMBOT label printers over Bluetooth LE.

It reads printer state (battery, label roll, labels left) and prints images
produced by plugins. Plugins are executables named niimbl-<name>; run
"niimbl plugins" to list them.`,
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return a.init()
		},
	}
	pf := root.PersistentFlags()
	pf.StringVar(&a.cfgPath, "config", config.Path(), "config file")
	pf.BoolVarP(&a.verbose, "verbose", "v", false, "verbose logging")
	pf.BoolVar(&a.trace, "trace", false, "log every packet sent to and received from the printer")
	pf.DurationVar(&a.timeout, "timeout", 20*time.Second, "time to find and connect to the printer")
	_ = root.MarkPersistentFlagFilename("config", "toml")

	root.AddGroup(
		&cobra.Group{ID: "printer", Title: "Printer commands:"},
		&cobra.Group{ID: "setup", Title: "Setup commands:"},
	)
	for _, c := range []*cobra.Command{a.printCmd(), a.statusCmd(), a.settingsCmd()} {
		c.GroupID = "printer"
		root.AddCommand(c)
	}
	for _, c := range []*cobra.Command{a.scanCmd(), a.printerCmd(), a.labelCmd(), a.pluginsCmd()} {
		c.GroupID = "setup"
		root.AddCommand(c)
	}
	root.SetHelpCommandGroupID("setup")
	root.SetCompletionCommandGroupID("setup")
	return root
}

// init loads config. It runs before every command, including shell
// completion requests, so it must stay cheap.
func (a *app) init() error {
	if a.log != nil {
		return nil
	}
	level := slog.LevelWarn
	if a.verbose || a.trace {
		level = slog.LevelDebug
	}
	a.log = slog.New(slog.NewTextHandler(a.stderr, &slog.HandlerOptions{Level: level}))
	cfg, err := config.Load(a.cfgPath)
	if err != nil {
		return err
	}
	a.cfg = cfg
	return nil
}

func (a *app) saveConfig() error {
	if err := a.cfg.Save(a.cfgPath); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}
	return nil
}
