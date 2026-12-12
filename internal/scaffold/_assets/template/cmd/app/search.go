package main

import (
	"context"

	"__GO_CRAFT_MODULE__/internal/config"
)

type searchReadiness func(context.Context) error

func openSearch(context.Context, *config.Config) (searchReadiness, error) {
	return func(context.Context) error { return nil }, nil
}
