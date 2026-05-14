package actions

import (
	"Simulation/internal/models"
)

type LifeCycleAction struct{}

func (live LifeCycleAction) Perform(m *models.WorldMap) {
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			currentPos := models.Position{X: x, Y: y}
			entity, exists := m.Entities[currentPos]
			if exists {
				if h, ok := entity.(*models.Herbivore); ok {
					if h.Hunger > 0 {
						h.Hunger -= 20
					} else {
						h.TakeDamage(30)
						if h.IsDead() {
							m.Set(currentPos, models.NewSkull(currentPos))
						}
					}
				}
				if p, ok := entity.(*models.Predator); ok {
					if p.Hunger > 0 {
						p.Hunger -= 20
					} else {
						p.TakeDamage(30)
						if p.IsDead() {
							m.Set(currentPos, models.NewSkull(currentPos))
						}
					}
				}
			}

		}
	}
}
