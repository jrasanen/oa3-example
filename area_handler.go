package main

import (
	"context"

	"example/api"
)

type AreaHandler struct{}

func (h *AreaHandler) CreateArea(_ context.Context, req *api.NewArea) (*api.Area, error) {
	area := api.Area{
		ID:     1,
		Name:   req.Name,
		Width:  req.Width,
		Height: req.Height,
	}
	if req.Description.IsSet() {
		area.Description = req.Description
	}
	return &area, nil
}

func (h *AreaHandler) ListAreas(_ context.Context) ([]api.Area, error) {
	return []api.Area{
		{
			ID:          1,
			Name:        "Foo",
			Description: api.NewOptAreaDescription("Bar"),
			Width:       400,
			Height:      300,
		},
		{
			ID:     2,
			Name:   "Xyz",
			Width:  500,
			Height: 450,
		},
	}, nil
}
