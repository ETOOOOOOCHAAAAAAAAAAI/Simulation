package actions

import (
	"Simulation/internal/models"
	"math/rand/v2"
)

type FactoryFunc func(models.Position) models.Occupier
type SpawnAction struct {
	Count   int
	Factory FactoryFunc
}

func (s SpawnAction) Perform(m *models.WorldMap) {
	for i := 0; i < s.Count; i++ {
		for {
			x := rand.IntN(m.Width)
			y := rand.IntN(m.Height)
			currentPos := models.Position{X: x, Y: y}
			if m.IsEmpty(currentPos) {
				entity := s.Factory(currentPos)
				m.Set(currentPos, entity)
				break
			}
		}

	}
}
