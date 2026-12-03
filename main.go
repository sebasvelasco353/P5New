package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/sebasvelasco353/P5New/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err := cli.RootCmd.ExecuteContext(ctx)
	if err != nil {
		os.Exit(1)
	}
}
