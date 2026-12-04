// Package cli creates commands and sub commands needed
package cli

import (
	"github.com/sebasvelasco353/P5New/internal/registry"
	"github.com/sebasvelasco353/P5New/internal/scaffold"
	"github.com/spf13/cobra"
)

var versionOverride string

var RootCmd = &cobra.Command{
	Use:   "p5new",
	Short: "creates a new P5.js project",
	Long:  `Creates a new P5.js project on the current folder either using a CDN or local install of the library.`,
	Args:  cobra.ExactArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("p5-version") {
			return registry.ValidateVersionOverride(cmd.Context(), versionOverride)
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		var version string
		if cmd.Flags().Changed("p5-version") {
			version = versionOverride
		} else {
			version, _ = registry.GetP5Version(cmd.Context())
		}
		return scaffold.CreateProject(cmd.Context(), args[0], "cdn", version)
	},
}

func init() {
	RootCmd.Flags().StringVar(&versionOverride, "p5-version", "", "override the resolved p5 version (must be 2.0.0 or newer)")
}
