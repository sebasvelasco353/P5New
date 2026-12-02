package main

import (
	"os"

	"github.com/sebasvelasco353/P5New/internal/cli"
)

func main() {
	err := cli.RootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
