package actions

import (
	"Simulation/internal/models"
)

type AttackAction struct{}

func (attack AttackAction) Perform(m *models.WorldMap) {
	var whoIsThis []models.Position
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			currentPos := models.Position{X: x, Y: y}
			entity, exists := m.Entities[currentPos]
			if exists && entity.Type() == models.PredatorType {
				whoIsThis = append(whoIsThis, currentPos)
			}
		}
	}

	for len(whoIsThis) > 0 {
		currentPos := whoIsThis[0]
		whoIsThis = whoIsThis[1:]
		_, exists := m.Entities[currentPos]
		if !exists {
			continue
		}

		newPos, found := BreadthFirstSearch(m, currentPos, models.HerbivoreType)
		if found {
			target, exists := m.Entities[newPos]
			if exists && target.Type() == models.HerbivoreType {
				if victim, ok := target.(models.Vulnerable); ok { //Type Assertation типо проверка имеет ли тип методы интерфейса
					victim.TakeDamage(50)
					entity, _ := m.Entities[currentPos]
					if p, ok := entity.(*models.Predator); ok {
						p.Hunger += 60
					}
					if victim.IsDead() {
						m.Set(newPos, models.NewSkull(newPos))
					}
				}
			}
			if !exists {
				m.Move(currentPos, newPos)
			} else if target.Type() == models.GrassType {
				// в теории волк может наступить на траву но тогда траву нужно удалить
				m.Remove(newPos)
				m.Move(currentPos, newPos)
			}

		}
	}
}
