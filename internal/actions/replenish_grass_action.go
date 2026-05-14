package actions

import (
	"Simulation/internal/models"
	"math/rand/v2"
)

type ReplenishGrassAction struct {
	MinGrassThreshold int
	SpawnCount        int
}

func (r ReplenishGrassAction) Perform(m *models.WorldMap) {
	grassCount := 0
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			currentPos := models.Position{X: x, Y: y}
			entity, exists := m.Entities[currentPos]
			if exists && entity.Type() == models.GrassType {
				grassCount++
			}
		}
	}
	if grassCount < r.MinGrassThreshold {
		for i := 0; i < r.SpawnCount; i++ {
			for {
				x := rand.IntN(m.Width)
				y := rand.IntN(m.Height)
				pos := models.Position{X: x, Y: y}
				if m.IsEmpty(pos) {
					m.Set(pos, models.NewGrass(pos))
					break
				}
			}
		}
	}
}
