package main

import (
	"context"

	"github.com/raphaelreyna/lminfer/pkg/commands/root"
	"github.com/raphaelreyna/lminfer/pkg/extensions"
)

func main() {
	ctx := context.Background()
	extensions.RegisterExtensions()
	err := root.ExecuteContext(ctx)
	if err != nil {
		panic(err)
	}
}
