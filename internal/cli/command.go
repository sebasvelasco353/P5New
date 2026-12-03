// Package cli creates commands and sub commands needed
package cli

import (
	"github.com/sebasvelasco353/P5New/internal/registry"
	"github.com/sebasvelasco353/P5New/internal/scaffold"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:   "p5new",
	Short: "creates a new P5.js project",
	Long:  `Creates a new P5.js project on the current folder either using a CDN or local install of the library.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		version, _ := registry.GetP5Version(cmd.Context())
		return scaffold.CreateProject(cmd.Context(), args[0], "cdn", version)
	},
}
