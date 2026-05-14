package render

import (
	"Simulation/internal/models"
	"fmt"
)

type Renderer struct{}

func (r Renderer) RenderMap(m *models.WorldMap) {
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			pos := models.Position{X: x, Y: y}
			entity, exists := m.Entities[pos]
			if exists {
				fmt.Print(getSymbol(entity) + " ")
			} else {
				fmt.Print(".  ")
			}
		}
		fmt.Println()
	}
	fmt.Println("----------------------")
}

func getSymbol(entity models.Occupier) string {
	switch entity.Type() {
	case models.HerbivoreType:
		return "🐑"
	case models.PredatorType:
		return "🐺"
	case models.GrassType:
		return "🌿"
	case models.RockType:
		return "🪨"
	case models.SkullType:
		return "💀"
	default:
		return "?"
	}
}
