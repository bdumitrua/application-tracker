// Command tracker is a self-hosted job application tracker.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/bdumitrua/application-tracker-go/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// A second Ctrl+C ends the process at once, also while a prompt waits for an answer
	context.AfterFunc(ctx, stop)
	code := cli.Run(ctx, os.Args[1:], cli.Env{In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv})
	stop()
	os.Exit(code)
}
