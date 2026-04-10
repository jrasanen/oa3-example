package main

import (
	"context"

	"example/api"
)

type LocatorHandler struct{}

func (h *LocatorHandler) CreateLocator(_ context.Context, req api.NewLocator) (api.Locator, error) {
	var locator api.Locator

	switch req.Type {
	case api.NewLocatorCeilingNewLocator:
		locator.SetLocatorCeiling(api.LocatorCeiling{
			ID:                 1,
			Name:               req.NewLocatorCeiling.Name,
			InstallationMethod: api.LocatorCeilingInstallationMethodCeiling,
		})

	case api.NewLocatorFloorNewLocator:
		locator.SetLocatorFloor(api.LocatorFloor{
			ID:                 1,
			Name:               req.NewLocatorFloor.Name,
			InstallationMethod: api.LocatorFloorInstallationMethodFloor,
		})

	case api.NewLocatorManualNewLocator:
		locator.SetLocatorManual(api.LocatorManual{
			ID:                 1,
			Name:               req.NewLocatorManual.Name,
			InstallationMethod: api.LocatorManualInstallationMethodManual,
			Pitch:              req.NewLocatorManual.Pitch,
			Roll:               req.NewLocatorManual.Roll,
		})
	}

	return locator, nil
}

func (h *LocatorHandler) ListLocators(_ context.Context) ([]api.Locator, error) {
	ceiling := api.NewLocatorCeilingLocator(api.LocatorCeiling{
		ID:                 1,
		Name:               "Foo",
		InstallationMethod: api.LocatorCeilingInstallationMethodCeiling,
	})
	manual := api.NewLocatorManualLocator(api.LocatorManual{
		ID:                 2,
		Name:               "Bar",
		InstallationMethod: api.LocatorManualInstallationMethodManual,
		Pitch:              45.0,
		Roll:               10.5,
	})
	return []api.Locator{ceiling, manual}, nil
}
