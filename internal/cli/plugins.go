package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/schorsch3000/Niimbl/internal/plugins"
	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

func (a *app) pluginsCmd() *cobra.Command {
	var showPaths bool
	cmd := &cobra.Command{
		Use:   "plugins",
		Short: "List installed plugins",
		Long: `List installed plugins.

Plugins are executables named niimbl-<name>. They are searched in
$NIIMBL_PLUGIN_PATH, the config's plugin_dirs, ` + plugins.UserDir() + `,
the directory of the niimbl binary, and $PATH.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			found := plugins.Discover(a.pluginDirs())
			if len(found) == 0 {
				fmt.Fprintln(a.stderr, "No plugins found.")
				return nil
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 4, 2, ' ', 0)
			for _, p := range found {
				var m *plugin.Manifest
				m, err := a.cache.Manifest(cmd.Context(), p)
				desc := ""
				if err != nil {
					desc = "BROKEN: " + err.Error()
				} else {
					desc = m.Description
				}
				if showPaths {
					fmt.Fprintf(tw, "%s\t%s\t%s\n", p.Name, desc, p.Path)
				} else {
					fmt.Fprintf(tw, "%s\t%s\n", p.Name, desc)
				}
			}
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVar(&showPaths, "paths", false, "show plugin locations")
	return cmd
}
