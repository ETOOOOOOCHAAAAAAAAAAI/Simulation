package actions

import "Simulation/internal/models"

type Action interface {
	Perform(m *models.WorldMap)
}
