package main

import (
	"context"
	"errors"
	"os"
	"os/signal"

	"github.com/sebasvelasco353/P5New/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err := cli.RootCmd.ExecuteContext(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			os.Exit(131)
		} else {
			os.Exit(1)
		}
	}
}
