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
					if victim.IsDead() {
						m.Remove(newPos)
					}
				}
			} else if !exists || target.Type() == models.GrassType {
				m.Remove(currentPos)
				m.Set(newPos, models.NewPredator(newPos))

				// разобраться с тем чтоб ставить старого волка а не нового
				// подумат насчет set() нужен ли вообще тут
				// подмуать насчет того чтоб оставлять скелеты на карте а не удалять их
				// подумать как сделать чтоб волк проходил через траву или мог стоять там же где трава типо сразу 2 обекта на одном коорд
				// реализовать систему голода для волка
			}
		}
	}
}
