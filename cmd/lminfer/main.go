package main

import (
	"context"

	"github.com/raphaelreyna/lminfer/pkg/commands/root"
)

func main() {
	ctx := context.Background()
	err := root.ExecuteContext(ctx)
	if err != nil {
		panic(err)
	}
}
