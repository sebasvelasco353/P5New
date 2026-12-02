package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:   "p5new",
	Short: "creates a new P5.js project",
	Long:  `Creates a new P5.js project on the current folder either using a CDN or local install of the library.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("new P5.js sketch named: %s\n", args[0])
		return nil
	},
}
