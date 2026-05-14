package actions

import (
	"Simulation/internal/models"
)

type MoveAction struct{}

func BreadthFirstSearch(m *models.WorldMap, startPos models.Position, targetType models.EntityType) (models.Position, bool) {
	var queue []models.Position
	visited := make(map[models.Position]bool)
	cameFrom := make(map[models.Position]models.Position)
	queue = append(queue, startPos)
	visited[startPos] = true
	for len(queue) > 0 {
		currentPos := queue[0] // берем первое
		queue = queue[1:]      // сразу же удаляем его из очереди

		entity, exists := m.Entities[currentPos]
		// если нашли цель и это не стартовая позиция
		if exists && entity.Type() == targetType && currentPos != startPos {
			pathPos := currentPos // начинаем обратную перемотку
			// крутим цикл пока не дойдем до стартовый позиций
			for cameFrom[pathPos] != startPos {
				pathPos = cameFrom[pathPos] // шагаем назад
			}
			return pathPos, true // самая первая клетка после овечки,вроде все понятно
		}
		neighbors := []models.Position{
			{X: currentPos.X, Y: currentPos.Y - 1},
			{X: currentPos.X, Y: currentPos.Y + 1},
			{X: currentPos.X - 1, Y: currentPos.Y},
			{X: currentPos.X + 1, Y: currentPos.Y},
		}
		for _, neighbor := range neighbors {
			if neighbor.X < 0 || neighbor.X >= m.Width || neighbor.Y < 0 || neighbor.Y >= m.Height {
				continue
			}
			entity, exists := m.Entities[neighbor]
			if exists {
				if entity.Type() != targetType && entity.Type() != models.GrassType {
					continue
				}
			}
			// добавляем только если мы там еще не были
			if !visited[neighbor] {
				visited[neighbor] = true        // сразу же подмечаем чтоб в будущем не приходилось сюда заходить
				cameFrom[neighbor] = currentPos // ЗАПИСЫВАЕМ ХЛЕБНУЮ КРОШКУ
				queue = append(queue, neighbor)
			}
		}
	}
	return models.Position{}, false
}

func (move MoveAction) Perform(m *models.WorldMap) {
	var whoIsThis []models.Position
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			currentPos := models.Position{X: x, Y: y}
			entity, exists := m.Entities[currentPos]
			if exists && entity.Type() == models.HerbivoreType {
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
		newPos, found := BreadthFirstSearch(m, currentPos, models.GrassType)
		if found {
			target, exists := m.Entities[newPos]

			if !exists {
				m.Move(currentPos, newPos)
			} else if target.Type() == models.GrassType {
				if h, ok := m.Entities[currentPos].(*models.Herbivore); ok {
					h.Hunger += 60
				}
				m.Remove(newPos)
				m.Move(currentPos, newPos)
			}
		}
	}
}
